package courseai

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/course"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

// Prompt files contain these placeholders. The sections come from the code that
// validates the output, so instructions and rules cannot diverge.
const (
	vocabularySection = "{{VOCABULARY}}"
	policySection     = "{{QUESTIONNAIRE_BOUNDS}}"
	componentsSection = "{{COMPONENTS}}"
)

// briefVocabulary describes the fields and closed values shared by both brief prompts.
func briefVocabulary() string {
	var text strings.Builder
	text.WriteString("Chemins de champ acceptés dans `fieldPath`, `field`, `fields` et `targetFields` :\n\n")
	for _, path := range brief.TargetBriefFieldPaths() {
		fmt.Fprintf(&text, "- `%s`", path)
		if values := brief.ClosedFieldValues(path); values != nil {
			fmt.Fprintf(&text, " : %s", quoted(values))
		}
		text.WriteString("\n")
	}
	fmt.Fprintf(&text, "\nConfiance : %s.\n", quoted(brief.EnumValues()["BriefConfidence"]))
	fmt.Fprintf(&text, "\nValeurs réservées aux options neutres : %s.", quoted(requirements.NeutralOptionValues()))
	return text.String()
}

func questionnaireBounds(policy requirements.QuestionnairePolicy) string {
	return fmt.Sprintf(`- %d questions sans parent au plus, %d questions en tout au plus ;
- profondeur de dépendance de %d au plus ;
- de 2 à %d options par question, option neutre comprise ;
- %d caractères au plus par question, %d par option.`, policy.MaxRootQuestions, policy.MaxQuestions,
		policy.MaxDependencyDepth, policy.MaxOptionsPerQuestion, policy.MaxQuestionLength, policy.MaxOptionLength)
}

// catalogInstructions writes the components of the frozen catalog of the course.
func catalogInstructions(catalog course.MDXCatalog) string {
	var text strings.Builder
	fmt.Fprintf(&text, "Bornes : %d caractères, %d composants et %d niveaux d'imbrication au plus.\n", catalog.MaxChars, catalog.MaxComponents, catalog.MaxDepth)
	fmt.Fprintf(&text, "\nLangages des blocs de code : %s.\n", quoted(catalog.CodeLanguages))
	for _, component := range catalog.Components {
		fmt.Fprintf(&text, "\n### %s\n\n%s\n", component.Name, component.Guidance)
		for _, attr := range component.Attrs {
			presence := "optionnel"
			if attr.Required {
				presence = "obligatoire"
			}
			if len(attr.Values) > 0 {
				fmt.Fprintf(&text, "\n- `%s` (%s) : %s.", attr.Name, presence, quoted(attr.Values))
			} else {
				fmt.Fprintf(&text, "\n- `%s` (%s) : texte de %d caractères au plus.", attr.Name, presence, attr.MaxLen)
			}
		}
		if len(component.Parents) > 0 {
			fmt.Fprintf(&text, "\n- Toujours placé dans %s.", quoted(component.Parents))
		}
		if len(component.Children) == 0 {
			text.WriteString("\n- Ne contient aucun composant.")
		} else {
			fmt.Fprintf(&text, "\n- Composants acceptés à l'intérieur : %s.", quoted(component.Children))
		}
		if component.MaxChildren > 0 {
			fmt.Fprintf(&text, "\n- De %d à %d composants enfants.", component.MinChildren, component.MaxChildren)
		}
		if component.MaxPerDoc > 0 {
			fmt.Fprintf(&text, "\n- %d par leçon au plus.", component.MaxPerDoc)
		}
		text.WriteString("\n")
		if component.Example != "" {
			fmt.Fprintf(&text, "\n````mdx\n%s\n````\n", component.Example)
		}
	}
	return strings.TrimRight(text.String(), "\n")
}

func quoted(values []string) string {
	items := slices.Clone(values)
	for index, item := range items {
		items[index] = "`" + textutil.CollapseWhitespace(item) + "`"
	}
	return strings.Join(items, ", ")
}
