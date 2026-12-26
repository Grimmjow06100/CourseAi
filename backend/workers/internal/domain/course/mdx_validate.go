package course

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// MDXRule names the rule a lesson breaks. The values are also the closed
// vocabulary of the validation metric.
type MDXRule string

const (
	MDXRuleExpression       MDXRule = "expression"
	MDXRuleESM              MDXRule = "esm"
	MDXRuleHTMLTag          MDXRule = "html_tag"
	MDXRuleUnknownComponent MDXRule = "unknown_component"
	MDXRuleUnknownAttribute MDXRule = "unknown_attribute"
	MDXRuleInvalidNesting   MDXRule = "invalid_nesting"
	MDXRuleUnbalancedTag    MDXRule = "unbalanced_tag"
	MDXRuleSize             MDXRule = "size"
	MDXRuleTemplate         MDXRule = "template"
	MDXRuleMermaid          MDXRule = "mermaid"
	MDXRuleImageOrLink      MDXRule = "image_or_link"
)

// MDXError locates one broken rule. Line and Column start at 1.
type MDXError struct {
	Line    int
	Column  int
	Rule    MDXRule
	Message string
}

func (e MDXError) Error() string { return fmt.Sprintf("ligne %d : %s", e.Line, e.Message) }

// MDXErrors holds every error of a lesson, in reading order.
type MDXErrors []MDXError

func (e MDXErrors) Error() string {
	messages := make([]string, len(e))
	for index, item := range e {
		messages[index] = item.Error()
	}
	return strings.Join(messages, " ; ")
}

// The lesson template is fixed: only the bounds of components are in the catalog.
const (
	minLessonSections = 2
	maxLessonSections = 5
	minPractices      = 1
	maxPractices      = 3
	maxReportedErrors = 20
)

var (
	practiceComponents = []string{"CheckPoint", "Exercise"}
	mermaidDiagrams    = []string{"flowchart", "sequenceDiagram", "classDiagram", "stateDiagram-v2", "erDiagram"}
	// The application displays the takeaways and the quiz itself.
	reservedHeading  = regexp.MustCompile(`(?i)^(?:à retenir|a retenir|key takeaways?|quiz)(?:[\s:?!.]|$)`)
	linkDefinition   = regexp.MustCompile(`^\s*\[[^\]^][^\]]*\]:\s*(.*)$`)
	setextUnderline  = regexp.MustCompile(`^\s*=+$`)
	nestedFence      = regexp.MustCompile("^\\s*(?:>|[-*+]\\s|\\d{1,9}[.)]\\s)[\\s>]*(?:```|~~~)")
	paragraphBreaker = regexp.MustCompile(`^\s*(?:[-*+]\s|\d{1,9}[.)]\s|#{1,6}\s|>|\|)`)
)

// ValidateLessonMDX checks a lesson against the frozen catalog of its course and
// against the lesson template. It returns MDXErrors.
func ValidateLessonMDX(content string, catalog MDXCatalog) error {
	validator := mdxValidator{catalog: catalog, uses: map[string]int{}}
	validator.run(content)
	if len(validator.errors) == 0 {
		return nil
	}
	slices.SortStableFunc(validator.errors, func(a, b MDXError) int { return a.Line - b.Line })
	return validator.errors[:min(len(validator.errors), maxReportedErrors)]
}

type mdxValidator struct {
	catalog    MDXCatalog
	errors     MDXErrors
	open       []*mdxInstance
	uses       map[string]int
	components int
	sections   int
	codeBlocks int
	practices  int
	intro      bool
}

type mdxInstance struct {
	component MDXComponent
	line      int
	children  []string
	body      []string
}

func (v *mdxValidator) fail(line, column int, rule MDXRule, format string, args ...any) {
	v.errors = append(v.errors, MDXError{Line: line, Column: column, Rule: rule, Message: fmt.Sprintf(format, args...)})
}

func (v *mdxValidator) run(content string) {
	if size := utf8.RuneCountInString(content); size > v.catalog.MaxChars {
		v.fail(1, 1, MDXRuleSize, "%d caractères, %d au plus", size, v.catalog.MaxChars)
	}
	if strings.ContainsAny(content, "\r\x00") {
		v.fail(1, 1, MDXRuleTemplate, "fins de ligne non normalisées")
	}
	lines := strings.Split(content, "\n")
	for index := 0; index < len(lines); index++ {
		if fence, ok := openingFence(lines[index]); ok {
			index = v.codeBlock(lines, index, fence)
			continue
		}
		previous := ""
		if index > 0 {
			previous = lines[index-1]
		}
		v.line(lines, index, previous)
	}
	last := len(lines)
	for _, instance := range v.open {
		v.fail(instance.line, 1, MDXRuleUnbalancedTag, "balise <%s> jamais fermée", instance.component.Name)
	}
	if v.components > v.catalog.MaxComponents {
		v.fail(last, 1, MDXRuleSize, "%d composants, %d au plus", v.components, v.catalog.MaxComponents)
	}
	for _, component := range v.catalog.Components {
		if component.MaxPerDoc > 0 && v.uses[component.Name] > component.MaxPerDoc {
			v.fail(last, 1, MDXRuleSize, "%d composants <%s>, %d au plus", v.uses[component.Name], component.Name, component.MaxPerDoc)
		}
	}
	if !v.intro {
		v.fail(1, 1, MDXRuleTemplate, "introduction absente avant la première section")
	}
	if v.sections < minLessonSections || v.sections > maxLessonSections {
		v.fail(last, 1, MDXRuleTemplate, "%d sections ##, attendu de %d à %d", v.sections, minLessonSections, maxLessonSections)
	}
	if v.codeBlocks == 0 {
		v.fail(last, 1, MDXRuleTemplate, "aucun bloc de code")
	}
	if v.practices < minPractices || v.practices > maxPractices {
		v.fail(last, 1, MDXRuleTemplate, "%d CheckPoint ou Exercise, attendu de %d à %d", v.practices, minPractices, maxPractices)
	}
}

// codeBlock checks a fenced block and returns the index of its last line.
func (v *mdxValidator) codeBlock(lines []string, start int, fence mdxFence) int {
	v.codeBlocks++
	if len(v.open) > 0 {
		v.addBody("```")
	}
	if !slices.Contains(v.catalog.CodeLanguages, fence.info) {
		v.fail(start+1, 1, MDXRuleTemplate, "langage de code %q inconnu", fence.info)
	}
	diagram := ""
	for index := start + 1; index < len(lines); index++ {
		line := lines[index]
		if fence.closedBy(line) {
			if !strings.HasPrefix(line, fence.indent) || strings.TrimLeft(line[len(fence.indent):], " \t") != line[len(fence.indent):] {
				v.fail(index+1, 1, MDXRuleTemplate, "fin de bloc de code mal indentée")
			}
			if fence.info == "mermaid" && !slices.Contains(mermaidDiagrams, diagram) {
				v.fail(start+2, 1, MDXRuleMermaid, "type de diagramme %q non autorisé", diagram)
			}
			return index
		}
		if line != "" && !strings.HasPrefix(line, fence.indent) {
			v.fail(index+1, 1, MDXRuleTemplate, "bloc de code mal indenté")
		}
		if fence.info == "mermaid" {
			if strings.Contains(line, "%%{") {
				v.fail(index+1, 1, MDXRuleMermaid, "directive Mermaid interdite")
			}
			if diagram == "" {
				diagram, _, _ = strings.Cut(strings.TrimSpace(line), " ")
			}
		}
	}
	v.fail(start+1, 1, MDXRuleTemplate, "bloc de code jamais fermé")
	return len(lines)
}

func (v *mdxValidator) line(lines []string, index int, previous string) {
	line, number := lines[index], index+1
	if strings.TrimSpace(line) == "" {
		if len(v.open) > 0 {
			v.addBody("")
		}
		return
	}
	trimmed := strings.TrimLeft(line, " \t")
	if match := mdxTagName.FindStringSubmatch(trimmed); match != nil {
		if component, known := v.catalog.component(match[1]); known {
			if trimmed != line {
				v.fail(number, 1, MDXRuleInvalidNesting, "balise <%s> indentée", component.Name)
			}
			tag, length, rule := parseTag(trimmed)
			if rule != "" {
				v.fail(number, length+1, rule, "%s", tagMessage(rule, tag.name))
				return
			}
			if strings.TrimSpace(trimmed[length:]) != "" {
				v.fail(number, length+1, MDXRuleInvalidNesting, "la balise <%s> doit être seule sur sa ligne", tag.name)
				return
			}
			next := ""
			if index+1 < len(lines) {
				next = lines[index+1]
			}
			if previous != "" || next != "" {
				v.fail(number, 1, MDXRuleInvalidNesting, "ligne vide absente autour de <%s>", tag.name)
			}
			v.tag(number, tag, component)
			return
		}
	}
	if strings.HasPrefix(line, "import ") || strings.HasPrefix(line, "export ") {
		v.fail(number, 1, MDXRuleESM, "import ou export interdit")
		return
	}
	if nestedFence.MatchString(line) {
		v.fail(number, 1, MDXRuleTemplate, "un bloc de code doit commencer sur sa propre ligne")
		return
	}
	if setextUnderline.MatchString(line) && previous != "" {
		v.fail(number, 1, MDXRuleTemplate, "titre souligné interdit")
	}
	if len(v.open) > 0 {
		v.addBody(line)
	}
	if match := mdxHeading.FindStringSubmatch(line); match != nil {
		v.heading(number, len(match[1]), match[2])
	} else if len(v.open) == 0 && v.sections == 0 {
		v.intro = true
	}
	v.prose(number, line)
}

func (v *mdxValidator) heading(number, level int, title string) {
	switch {
	case level < 2 || level > 4:
		v.fail(number, 1, MDXRuleTemplate, "titre de niveau %d interdit", level)
	case reservedHeading.MatchString(strings.Trim(title, " *_")):
		v.fail(number, 1, MDXRuleTemplate, "la section « %s » est affichée par l'application", title)
	case level == 2 && len(v.open) == 0:
		v.sections++
	}
}

func tagMessage(rule MDXRule, name string) string {
	switch rule {
	case MDXRuleExpression:
		return fmt.Sprintf("expression interdite dans <%s>", name)
	case MDXRuleUnknownAttribute:
		return fmt.Sprintf("attribut mal écrit dans <%s>", name)
	default:
		return fmt.Sprintf("balise <%s> incomplète", name)
	}
}

func (v *mdxValidator) tag(number int, tag mdxTag, component MDXComponent) {
	if tag.closing {
		if len(v.open) == 0 || v.open[len(v.open)-1].component.Name != tag.name {
			v.fail(number, 1, MDXRuleUnbalancedTag, "balise </%s> sans ouverture correspondante", tag.name)
			return
		}
		instance := v.open[len(v.open)-1]
		v.open = v.open[:len(v.open)-1]
		v.close(instance)
		return
	}
	v.components++
	v.uses[tag.name]++
	if slices.Contains(practiceComponents, tag.name) {
		v.practices++
	}
	v.attributes(number, tag, component)
	if len(v.open) == 0 {
		if len(component.Parents) > 0 {
			v.fail(number, 1, MDXRuleInvalidNesting, "<%s> doit être dans <%s>", tag.name, strings.Join(component.Parents, "> ou <"))
		}
	} else {
		parent := v.open[len(v.open)-1]
		parent.children = append(parent.children, tag.name)
		if !slices.Contains(parent.component.Children, tag.name) {
			v.fail(number, 1, MDXRuleInvalidNesting, "<%s> interdit dans <%s>", tag.name, parent.component.Name)
		}
	}
	instance := &mdxInstance{component: component, line: number}
	if tag.selfClosing {
		v.close(instance)
		return
	}
	v.open = append(v.open, instance)
	if len(v.open) > v.catalog.MaxDepth {
		v.fail(number, 1, MDXRuleInvalidNesting, "%d composants imbriqués, %d au plus", len(v.open), v.catalog.MaxDepth)
	}
}

func (v *mdxValidator) attributes(number int, tag mdxTag, component MDXComponent) {
	seen := map[string]bool{}
	for _, given := range tag.attrs {
		index := slices.IndexFunc(component.Attrs, func(attr MDXAttr) bool { return attr.Name == given.name })
		if index < 0 || seen[given.name] {
			v.fail(number, 1, MDXRuleUnknownAttribute, "attribut %s inconnu ou répété dans <%s>", given.name, tag.name)
			continue
		}
		seen[given.name] = true
		attr, value := component.Attrs[index], strings.TrimSpace(given.value)
		switch {
		case value == "" || strings.ContainsAny(value, "{}<"):
			v.fail(number, 1, MDXRuleUnknownAttribute, "valeur de %s interdite dans <%s>", attr.Name, tag.name)
		case len(attr.Values) > 0 && !slices.Contains(attr.Values, given.value):
			v.fail(number, 1, MDXRuleUnknownAttribute, "%s=%q, attendu %s", attr.Name, given.value, strings.Join(attr.Values, ", "))
		case attr.MaxLen > 0 && utf8.RuneCountInString(value) > attr.MaxLen:
			v.fail(number, 1, MDXRuleUnknownAttribute, "%s de <%s> dépasse %d caractères", attr.Name, tag.name, attr.MaxLen)
		}
	}
	for _, attr := range component.Attrs {
		if attr.Required && !seen[attr.Name] {
			v.fail(number, 1, MDXRuleUnknownAttribute, "attribut %s absent de <%s>", attr.Name, tag.name)
		}
	}
}

func (v *mdxValidator) addBody(line string) {
	instance := v.open[len(v.open)-1]
	instance.body = append(instance.body, line)
}

// close checks the content of a component once its closing tag is read.
func (v *mdxValidator) close(instance *mdxInstance) {
	component, name := instance.component, instance.component.Name
	count := len(instance.children)
	if count < component.MinChildren || (component.MaxChildren > 0 && count > component.MaxChildren) {
		v.fail(instance.line, 1, MDXRuleInvalidNesting, "<%s> contient %d composants, attendu de %d à %d", name, count, component.MinChildren, component.MaxChildren)
	}
	if component.UniqueChildren && len(slices.Compact(slices.Sorted(slices.Values(instance.children)))) != count {
		v.fail(instance.line, 1, MDXRuleInvalidNesting, "<%s> répète un composant", name)
	}
	body := instance.body
	for len(body) > 0 && body[0] == "" {
		body = body[1:]
	}
	for len(body) > 0 && body[len(body)-1] == "" {
		body = body[:len(body)-1]
	}
	if component.Content == MDXContentComponents {
		if len(body) > 0 {
			v.fail(instance.line, 1, MDXRuleInvalidNesting, "<%s> ne contient que des composants", name)
		}
		return
	}
	if len(body) == 0 {
		v.fail(instance.line, 1, MDXRuleInvalidNesting, "<%s> n'a pas de texte", name)
		return
	}
	valid := true
	switch component.Content {
	case MDXContentList:
		valid = mdxListItem.MatchString(body[0]) && !slices.ContainsFunc(body, func(line string) bool {
			return line != "" && !mdxListItem.MatchString(line) && !strings.HasPrefix(line, "  ")
		})
	case MDXContentTree:
		valid = !slices.ContainsFunc(body, func(line string) bool {
			return line != "" && (!mdxListItem.MatchString(line) || strings.Contains(line, "`") || strings.Contains(line, "]("))
		})
	case MDXContentParagraph:
		valid = !slices.ContainsFunc(body, func(line string) bool {
			return line == "" || line == "```" || paragraphBreaker.MatchString(line)
		})
	}
	if !valid {
		v.fail(instance.line, 1, MDXRuleInvalidNesting, "contenu de <%s> interdit, attendu : %s", name, contentName(component.Content))
	}
}

func contentName(content MDXContent) string {
	switch content {
	case MDXContentList:
		return "une seule liste"
	case MDXContentTree:
		return "une seule liste imbriquée, sans code ni lien"
	default:
		return "un seul paragraphe"
	}
}

// prose refuses in one line what MDX would execute or what the reader must not load.
func (v *mdxValidator) prose(number int, line string) {
	visible := []byte(line)
	table := strings.HasPrefix(strings.TrimLeft(line, " \t"), "|")
	for position := 0; position < len(line); {
		character, rest := line[position], line[position:]
		column, length := utf8.RuneCountInString(line[:position])+1, 1
		switch {
		case character == '\\' && len(rest) > 1 && isASCIIPunctuation(rest[1]):
			length = 2
			copy(visible[position:], "  ")
		case character == '`':
			span, ticks := inlineCode(rest)
			if span == 0 {
				v.fail(number, column, MDXRuleTemplate, "code en ligne jamais fermé")
				span = ticks
			} else if table && escapePipes(rest[:span]) != rest[:span] {
				v.fail(number, column, MDXRuleTemplate, "barre verticale non échappée dans un tableau")
			}
			length = span
			copy(visible[position:], strings.Repeat(" ", span))
		case character == '{' || character == '}':
			v.fail(number, column, MDXRuleExpression, "accolade non échappée")
		case character == '<':
			length = v.inlineTag(number, column, rest)
		}
		position += length
	}
	v.links(number, string(visible))
}

func (v *mdxValidator) inlineTag(number, column int, rest string) int {
	if mdxAutolink.MatchString(rest) {
		v.fail(number, column, MDXRuleImageOrLink, "autolien interdit")
		return 1
	}
	tag, length, rule := parseTag(rest)
	_, known := v.catalog.component(tag.name)
	switch {
	case tag.name == "" || tag.name[0] >= 'a':
		v.fail(number, column, MDXRuleHTMLTag, "balise HTML ou « < » non échappé")
	case !known:
		v.fail(number, column, MDXRuleUnknownComponent, "composant inconnu <%s>", tag.name)
	default:
		v.fail(number, column, MDXRuleInvalidNesting, "composant <%s> au milieu d'une ligne", tag.name)
	}
	if rule == "" {
		return length
	}
	return 1
}

func (v *mdxValidator) links(number int, visible string) {
	if position := strings.Index(visible, "!["); position >= 0 {
		v.fail(number, position+1, MDXRuleImageOrLink, "image interdite")
	}
	for offset := 0; ; {
		position := strings.Index(visible[offset:], "](")
		if position < 0 {
			break
		}
		offset += position + 2
		if !strings.HasPrefix(strings.TrimLeft(visible[offset:], " \t"), "https://") {
			v.fail(number, offset, MDXRuleImageOrLink, "seuls les liens https:// sont autorisés")
		}
	}
	if match := linkDefinition.FindStringSubmatch(visible); match != nil && !strings.HasPrefix(match[1], "https://") {
		v.fail(number, 1, MDXRuleImageOrLink, "seuls les liens https:// sont autorisés")
	}
}
