package course

import (
	"slices"
	"strings"
)

// MDXFix names one kind of safe correction.
type MDXFix string

const (
	MDXFixEscapeBrace  MDXFix = "escape_brace"
	MDXFixEscapeLT     MDXFix = "escape_lt"
	MDXFixHeadingLevel MDXFix = "heading_level"
	MDXFixCodeLanguage MDXFix = "code_language"
	MDXFixBlankLines   MDXFix = "blank_lines"
)

// languageAliases are the names models often use for an accepted language.
var languageAliases = map[string]string{
	"sh": "bash", "shell": "bash", "zsh": "bash", "console": "terminal", "golang": "go", "py": "python",
	"js": "javascript", "jsx": "javascript", "ts": "typescript", "tsx": "typescript", "yml": "yaml",
	"docker": "dockerfile", "tf": "hcl", "terraform": "hcl", "postgresql": "sql",
}

// NormalizeLessonMDX applies safe and deterministic corrections that keep the
// meaning of a lesson, and counts them. What looks like code is left as is, so
// that ValidateLessonMDX refuses it.
func NormalizeLessonMDX(content string, catalog MDXCatalog) (string, map[MDXFix]int) {
	content = strings.TrimPrefix(strings.NewReplacer("\r\n", "\n", "\r", "\n", "\x00", "").Replace(content), "\ufeff")
	normalizer := mdxNormalizer{catalog: catalog, fixes: map[MDXFix]int{}}
	var fence *mdxFence
	for line := range strings.SplitSeq(content, "\n") {
		line = strings.TrimRight(line, " \t")
		if fence != nil {
			closing := fence.closedBy(line)
			if closing {
				line = fence.indent + strings.TrimSpace(line)
			} else if line != "" && !strings.HasPrefix(line, fence.indent) {
				line = fence.indent + strings.TrimLeft(line, " \t")
			}
			normalizer.lines = append(normalizer.lines, line)
			if closing {
				fence = nil
			}
			continue
		}
		if opened, ok := openingFence(line); ok {
			normalizer.separateFromTag()
			normalizer.lines = append(normalizer.lines, opened.indent+opened.marker+normalizer.language(opened))
			fence = &opened
			continue
		}
		normalizer.prose(line)
	}
	return strings.Trim(strings.Join(normalizer.lines, "\n"), "\n"), normalizer.fixes
}

type mdxNormalizer struct {
	catalog  MDXCatalog
	fixes    map[MDXFix]int
	lines    []string
	afterTag bool
}

func (n *mdxNormalizer) language(fence mdxFence) string {
	language := strings.ToLower(fence.language())
	if alias, known := languageAliases[language]; known && !slices.Contains(n.catalog.CodeLanguages, language) {
		language = alias
	}
	if !slices.Contains(n.catalog.CodeLanguages, language) {
		language = fallbackCodeLanguage
	}
	if language != fence.info {
		n.fixes[MDXFixCodeLanguage]++
	}
	return language
}

// separateFromTag adds the blank line that must follow a component tag.
func (n *mdxNormalizer) separateFromTag() {
	if n.afterTag {
		n.lines = append(n.lines, "")
		n.fixes[MDXFixBlankLines]++
	}
	n.afterTag = false
}

func (n *mdxNormalizer) tag(text string) {
	if len(n.lines) > 0 && n.lines[len(n.lines)-1] != "" {
		n.lines = append(n.lines, "")
		n.fixes[MDXFixBlankLines]++
	}
	n.lines = append(n.lines, text)
	n.afterTag = true
}

// prose handles one line outside code blocks. Component tags written at the
// beginning or at the end of a line are moved to their own line.
func (n *mdxNormalizer) prose(line string) {
	if line == "" {
		n.lines = append(n.lines, "")
		n.afterTag = false
		return
	}
	text := strings.TrimLeft(line, " \t")
	for {
		length := n.catalogTag(text)
		if length == 0 {
			break
		}
		n.tag(text[:length])
		text = strings.TrimSpace(text[length:])
		line = text
	}
	if text == "" {
		return
	}
	closings := []string{}
	for {
		start := strings.LastIndex(line, "</")
		if start < 0 || start+n.catalogTag(line[start:]) != len(line) || insideInlineCode(line, start) {
			break
		}
		closings = append([]string{line[start:]}, closings...)
		line = strings.TrimRight(line[:start], " \t")
	}
	if line != "" {
		n.separateFromTag()
		n.lines = append(n.lines, n.escape(n.heading(line)))
	}
	for _, closing := range closings {
		n.tag(closing)
	}
}

// catalogTag returns the length of the well-formed catalog tag that starts text.
func (n *mdxNormalizer) catalogTag(text string) int {
	if !strings.HasPrefix(text, "<") {
		return 0
	}
	tag, length, rule := parseTag(text)
	if _, known := n.catalog.component(tag.name); !known || rule != "" {
		return 0
	}
	return length
}

func (n *mdxNormalizer) heading(line string) string {
	match := mdxHeading.FindStringSubmatch(line)
	if match == nil || match[2] == "" {
		return line
	}
	level := min(max(len(match[1]), 2), 4)
	if level == len(match[1]) {
		return line
	}
	n.fixes[MDXFixHeadingLevel]++
	return strings.Repeat("#", level) + " " + match[2]
}

// escape protects the braces and the "<" that MDX would read as code.
func (n *mdxNormalizer) escape(line string) string {
	var result strings.Builder
	table := strings.HasPrefix(strings.TrimLeft(line, " \t"), "|")
	for position := 0; position < len(line); {
		character, rest := line[position], line[position:]
		length := 1
		switch {
		case character == '\\' && len(rest) > 1 && isASCIIPunctuation(rest[1]):
			length = 2
			result.WriteString(rest[:length])
		case character == '`':
			span, ticks := inlineCode(rest)
			if span == 0 {
				length = ticks
				result.WriteString(strings.Repeat("\\`", ticks))
				break
			}
			length = span
			if table {
				result.WriteString(escapePipes(rest[:span]))
			} else {
				result.WriteString(rest[:span])
			}
		case character == '{' || character == '}':
			n.fixes[MDXFixEscapeBrace]++
			result.WriteString("\\" + rest[:1])
		case character == '<' && !looksLikeCode(rest, position > 0 && isWordByte(line[position-1]), n.catalog):
			n.fixes[MDXFixEscapeLT]++
			result.WriteString("\\<")
		case character == '<':
			// Keep the attributes as written: the validator refuses this tag.
			if _, tagLength, rule := parseTag(rest); rule == "" {
				length = tagLength
			}
			result.WriteString(rest[:length])
		default:
			result.WriteByte(character)
		}
		position += length
	}
	return result.String()
}

// escapePipes keeps a table cell whole when its code contains a pipe.
func escapePipes(code string) string {
	var result strings.Builder
	for position := range len(code) {
		if code[position] == '|' && code[position-1] != '\\' {
			result.WriteByte('\\')
		}
		result.WriteByte(code[position])
	}
	return result.String()
}

func insideInlineCode(line string, target int) bool {
	for position := 0; position < target; {
		switch {
		case line[position] == '\\':
			position += 2
		case line[position] == '`':
			span, ticks := inlineCode(line[position:])
			if span == 0 {
				span = ticks
			}
			if position+span > target {
				return true
			}
			position += span
		default:
			position++
		}
	}
	return false
}
