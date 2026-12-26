package course

import (
	"regexp"
	"slices"
	"strings"
)

// The scanner below reads the restricted MDX of a lesson line by line. It is
// stricter than MDX: component tags stand alone on a line, inline code ends on
// the line where it starts, and a code block keeps the indentation of its fence.
// A shared corpus checks that remark-mdx accepts what it accepts.

var (
	mdxHeading       = regexp.MustCompile(`^\s*(#{1,6})(?:\s+(.*))?$`)
	mdxListItem      = regexp.MustCompile(`^\s*(?:[-*+]|\d{1,9}[.)])\s+\S`)
	mdxTagName       = regexp.MustCompile(`^</?([A-Za-z][A-Za-z0-9.:-]*)`)
	mdxAttribute     = regexp.MustCompile(`^([A-Za-z_:][A-Za-z0-9_:.-]*)`)
	mdxAutolink      = regexp.MustCompile(`^<(?:[A-Za-z][A-Za-z0-9+.-]*:[^\s<>]*|[^\s<>@]+@[^\s<>]+)>`)
	mdxTagAttributes = regexp.MustCompile(`^\s+[A-Za-z_:][A-Za-z0-9_:.-]*\s*=`)
)

var htmlElements = strings.Fields(`a abbr address article aside audio b base bdi bdo blockquote body br button canvas
	caption cite code col colgroup data datalist dd del details dfn dialog div dl dt em embed fieldset figcaption
	figure font footer form frame frameset h1 h2 h3 h4 h5 h6 head header hr html i iframe img input ins kbd label
	legend li link main map mark marquee math menu meta meter nav noscript object ol optgroup option output p param
	picture pre progress q rp rt ruby s samp script search section select slot small source span strike strong style
	sub summary sup svg table tbody td template textarea tfoot th thead time title tr track tt u ul var video wbr`)

// mdxFence is the opening line of a fenced code block.
type mdxFence struct {
	indent string
	marker string
	info   string
}

func openingFence(line string) (mdxFence, bool) {
	trimmed := strings.TrimLeft(line, " \t")
	indent := line[:len(line)-len(trimmed)]
	for _, character := range []string{"`", "~"} {
		info := strings.TrimLeft(trimmed, character)
		size := len(trimmed) - len(info)
		if size < 3 || (character == "`" && strings.Contains(info, "`")) {
			continue
		}
		return mdxFence{indent: indent, marker: trimmed[:size], info: strings.TrimSpace(info)}, true
	}
	return mdxFence{}, false
}

func (f mdxFence) closedBy(line string) bool {
	trimmed := strings.TrimSpace(line)
	return len(trimmed) >= len(f.marker) && strings.Trim(trimmed, f.marker[:1]) == ""
}

func (f mdxFence) language() string {
	language, _, _ := strings.Cut(f.info, " ")
	return language
}

type mdxTag struct {
	name        string
	closing     bool
	selfClosing bool
	attrs       []mdxTagAttr
}

type mdxTagAttr struct{ name, value string }

// parseTag reads the tag at the beginning of text and returns its length. The
// rule is empty when the tag is well formed.
func parseTag(text string) (tag mdxTag, length int, rule MDXRule) {
	match := mdxTagName.FindStringSubmatch(text)
	if match == nil {
		return mdxTag{}, 0, MDXRuleHTMLTag
	}
	tag.name, tag.closing = match[1], strings.HasPrefix(text, "</")
	position := len(match[0])
	for {
		rest := text[position:]
		trimmed := strings.TrimLeft(rest, " \t")
		position += len(rest) - len(trimmed)
		switch {
		case trimmed == "":
			return tag, position, MDXRuleUnbalancedTag
		case trimmed[0] == '>':
			return tag, position + 1, ""
		case strings.HasPrefix(trimmed, "/>"):
			tag.selfClosing = true
			return tag, position + 2, ""
		case trimmed[0] == '{':
			return tag, position, MDXRuleExpression
		}
		name := mdxAttribute.FindString(trimmed)
		if name == "" || tag.closing || len(rest) == len(trimmed) {
			return tag, position, MDXRuleUnknownAttribute
		}
		value, quoted := strings.CutPrefix(trimmed[len(name):], `="`)
		if !quoted {
			if strings.HasPrefix(trimmed[len(name):], "={") {
				return tag, position, MDXRuleExpression
			}
			return tag, position, MDXRuleUnknownAttribute
		}
		value, _, closed := strings.Cut(value, `"`)
		if !closed {
			return tag, position, MDXRuleUnknownAttribute
		}
		tag.attrs = append(tag.attrs, mdxTagAttr{name: name, value: value})
		position += len(name) + len(value) + 3
	}
}

// inlineCode returns the length of the code span that starts at the beginning of
// text, or zero when it does not end on this line.
func inlineCode(text string) (length, ticks int) {
	ticks = len(text) - len(strings.TrimLeft(text, "`"))
	for position := ticks; position < len(text); {
		if text[position] != '`' {
			position++
			continue
		}
		run := len(text[position:]) - len(strings.TrimLeft(text[position:], "`"))
		position += run
		if run == ticks {
			return position, ticks
		}
	}
	return 0, ticks
}

func isASCIIPunctuation(character byte) bool {
	return strings.IndexByte("!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~", character) >= 0
}

func isWordByte(character byte) bool {
	return character >= 0x80 || character == '_' || (character >= '0' && character <= '9') ||
		(character >= 'a' && character <= 'z') || (character >= 'A' && character <= 'Z')
}

// looksLikeCode reports whether the "<" at the beginning of text opens a tag,
// a comment or an autolink. Those are refused and never repaired, unlike a
// comparison (a < b), a generic type (Map<String>) or a placeholder (<host>).
func looksLikeCode(text string, afterWord bool, catalog MDXCatalog) bool {
	if strings.HasPrefix(text, "<!") || mdxAutolink.MatchString(text) {
		return true
	}
	match := mdxTagName.FindStringSubmatch(text)
	if match == nil {
		return false
	}
	name, rest := match[1], text[len(match[0]):]
	afterWord = afterWord && !strings.HasPrefix(text, "</")
	if _, known := catalog.component(name); known {
		return true
	}
	if rest != "" && !strings.ContainsRune(" \t/>", rune(rest[0])) {
		return false
	}
	if mdxTagAttributes.MatchString(rest) {
		return true
	}
	if slices.Contains(htmlElements, strings.ToLower(name)) {
		return len(name) > 1 || !afterWord
	}
	return name[0] >= 'A' && name[0] <= 'Z' && len(name) > 1 && !afterWord
}
