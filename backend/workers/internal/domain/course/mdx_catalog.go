package course

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// MDXCatalog is the frozen list of components that the lessons of one course
// may use. The API stores the versions and sends one with each lesson job: this
// package only knows how to apply a catalog.
type MDXCatalog struct {
	Version       int            `json:"version"`
	Components    []MDXComponent `json:"components"`
	CodeLanguages []string       `json:"codeLanguages"`
	MaxChars      int            `json:"maxChars"`
	MaxComponents int            `json:"maxComponents"`
	MaxDepth      int            `json:"maxDepth"`
}

type MDXComponent struct {
	Name string `json:"name"`
	// Guidance and Example are written in the prompt of the lesson.
	Guidance string    `json:"guidance"`
	Example  string    `json:"example,omitempty"`
	Attrs    []MDXAttr `json:"attrs"`
	// Parents is empty when the component is allowed at the root of a lesson.
	Parents  []string `json:"parents,omitempty"`
	Children []string `json:"children,omitempty"`
	// MinChildren and MaxChildren count the direct child components.
	MinChildren int `json:"minChildren,omitempty"`
	MaxChildren int `json:"maxChildren,omitempty"`
	// UniqueChildren refuses two children with the same name.
	UniqueChildren bool       `json:"uniqueChildren,omitempty"`
	Content        MDXContent `json:"content"`
	MaxPerDoc      int        `json:"maxPerDoc,omitempty"`
}

type MDXAttr struct {
	Name     string `json:"name"`
	Required bool   `json:"required"`
	// Values is empty for a free text limited by MaxLen.
	Values []string `json:"values,omitempty"`
	MaxLen int      `json:"maxLen,omitempty"`
}

// MDXContent says what a component contains besides its child components.
type MDXContent string

const (
	MDXContentMarkdown   MDXContent = "markdown"
	MDXContentComponents MDXContent = "components"
	MDXContentList       MDXContent = "list"
	MDXContentTree       MDXContent = "tree"
	MDXContentParagraph  MDXContent = "paragraph"
)

var (
	mdxComponentName = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)
	mdxAttrName      = regexp.MustCompile(`^[a-z][A-Za-z0-9]*$`)
	mdxContents      = []MDXContent{MDXContentMarkdown, MDXContentComponents, MDXContentList, MDXContentTree, MDXContentParagraph}
)

// fallbackCodeLanguage replaces a language the reader cannot highlight.
const fallbackCodeLanguage = "text"

// Validate checks the consistency of a received catalog.
func (c MDXCatalog) Validate() error {
	if c.Version < 1 || c.MaxChars < 1 || c.MaxComponents < 1 || c.MaxDepth < 1 {
		return fmt.Errorf("%w: version or bounds", ErrInvalidMDXCatalog)
	}
	if !slices.Contains(c.CodeLanguages, fallbackCodeLanguage) {
		return fmt.Errorf("%w: code languages must include %s", ErrInvalidMDXCatalog, fallbackCodeLanguage)
	}
	components := make(map[string]MDXComponent, len(c.Components))
	for _, component := range c.Components {
		if _, duplicate := components[component.Name]; duplicate || !mdxComponentName.MatchString(component.Name) {
			return fmt.Errorf("%w: component name %q", ErrInvalidMDXCatalog, component.Name)
		}
		if err := component.validate(); err != nil {
			return err
		}
		components[component.Name] = component
	}
	for _, component := range c.Components {
		for _, parent := range component.Parents {
			if !slices.Contains(components[parent].Children, component.Name) {
				return fmt.Errorf("%w: %s does not accept its child %s", ErrInvalidMDXCatalog, parent, component.Name)
			}
		}
		for _, child := range component.Children {
			target, known := components[child]
			if !known || (len(target.Parents) > 0 && !slices.Contains(target.Parents, component.Name)) {
				return fmt.Errorf("%w: %s cannot contain %s", ErrInvalidMDXCatalog, component.Name, child)
			}
		}
		if component.reaches(component.Name, components, map[string]bool{}) {
			return fmt.Errorf("%w: %s can contain itself", ErrInvalidMDXCatalog, component.Name)
		}
	}
	return nil
}

func (c MDXComponent) validate() error {
	if !slices.Contains(mdxContents, c.Content) || (c.Content == MDXContentComponents && len(c.Children) == 0) {
		return fmt.Errorf("%w: content of %s", ErrInvalidMDXCatalog, c.Name)
	}
	if c.MinChildren < 0 || c.MaxPerDoc < 0 || (c.MaxChildren > 0 && c.MaxChildren < c.MinChildren) || c.MaxChildren < 0 ||
		(len(c.Children) == 0 && c.MinChildren+c.MaxChildren > 0) {
		return fmt.Errorf("%w: bounds of %s", ErrInvalidMDXCatalog, c.Name)
	}
	seen := map[string]bool{}
	for _, attr := range c.Attrs {
		// An event handler or a style must never reach the browser.
		if seen[attr.Name] || !mdxAttrName.MatchString(attr.Name) || strings.HasPrefix(attr.Name, "on") ||
			slices.Contains([]string{"style", "className", "class", "id", "href", "src", "ref", "key"}, attr.Name) {
			return fmt.Errorf("%w: attribute %q of %s", ErrInvalidMDXCatalog, attr.Name, c.Name)
		}
		if len(attr.Values) == 0 && attr.MaxLen < 1 {
			return fmt.Errorf("%w: attribute %s of %s has no bound", ErrInvalidMDXCatalog, attr.Name, c.Name)
		}
		seen[attr.Name] = true
	}
	return nil
}

func (c MDXComponent) reaches(name string, components map[string]MDXComponent, visited map[string]bool) bool {
	for _, child := range c.Children {
		if child == name {
			return true
		}
		if !visited[child] {
			visited[child] = true
			if components[child].reaches(name, components, visited) {
				return true
			}
		}
	}
	return false
}

func (c MDXCatalog) component(name string) (MDXComponent, bool) {
	index := slices.IndexFunc(c.Components, func(component MDXComponent) bool { return component.Name == name })
	if index < 0 {
		return MDXComponent{}, false
	}
	return c.Components[index], true
}
