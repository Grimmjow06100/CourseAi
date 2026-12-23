package requirements

import (
	"fmt"
	"slices"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

// ValidateGeneratedInteraction applies to new proposals only. Historical rounds
// remain readable and answerable using their original interaction contract.
func (q QuestionnaireQuestion) ValidateGeneratedInteraction() error {
	if len(q.TargetFields) != 1 {
		return fmt.Errorf("%w: each generated question must target exactly one field", ErrInvalidQuestionnaire)
	}
	field := q.TargetFields[0]
	if field == "environment" {
		return fmt.Errorf("%w: ask about one specific environment field", ErrInvalidQuestionnaire)
	}
	want := questionnaireFieldType(field)
	if want != "" && q.Type != want {
		return fmt.Errorf("%w: field %s requires question type %s", ErrInvalidQuestionnaire, field, want)
	}
	return nil
}

type QuestionnaireQuestion struct {
	ID           string                    `json:"id"`
	TargetFields []brief.BriefFieldPath    `json:"targetFields"`
	Type         QuestionnaireQuestionType `json:"type"`
	Question     string                    `json:"question"`
	Required     bool                      `json:"required"`
	Priority     int                       `json:"priority"`
	Options      []QuestionnaireOption     `json:"options"`
	DependsOn    *QuestionCondition        `json:"dependsOn"`
	MaxAnswers   int                       `json:"maxAnswers"`
	MaxLength    int                       `json:"maxLength"`
}

func (q QuestionnaireQuestion) Validate(policy QuestionnairePolicy) error {
	if err := policy.Validate(); err != nil {
		return err
	}
	if err := domain.RequireNotBlank("question id", q.ID); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidQuestionnaire, err)
	}
	if err := domain.RequireNotBlank("question text", q.Question); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidQuestionnaire, err)
	}
	if len([]rune(q.Question)) > policy.MaxQuestionLength {
		return fmt.Errorf("%w: question length", ErrInvalidQuestionnaire)
	}
	targetFields, err := brief.NormalizeFieldPaths(q.TargetFields)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidQuestionnaire, err)
	}
	if len(targetFields) == 0 {
		return fmt.Errorf("%w: target fields", ErrInvalidQuestionnaire)
	}
	if len(targetFields) != len(q.TargetFields) {
		return fmt.Errorf("%w: duplicate target field", ErrInvalidQuestionnaire)
	}
	if err := q.Type.Validate(); err != nil {
		return err
	}
	if q.Priority < 0 {
		return fmt.Errorf("%w: question priority", ErrInvalidQuestionnaire)
	}
	if q.MaxLength < 0 || q.MaxLength > policy.MaxAnswerLength {
		return fmt.Errorf("%w: answer length", ErrInvalidQuestionnaire)
	}
	switch q.Type {
	case QuestionnaireQuestionSingleChoice, QuestionnaireQuestionMultiChoice:
		if len(q.Options) < 2 || len(q.Options) > policy.MaxOptionsPerQuestion {
			return fmt.Errorf("%w: question options", ErrInvalidQuestionnaire)
		}
		seen := make(map[string]struct{}, len(q.Options))
		for _, option := range q.Options {
			value := textutil.CollapseWhitespace(option.Value)
			label := textutil.CollapseWhitespace(option.Label)
			if value == "" || label == "" {
				return fmt.Errorf("%w: question option", ErrInvalidQuestionnaire)
			}
			if len([]rune(value)) > policy.MaxOptionLength || len([]rune(label)) > policy.MaxOptionLength {
				return fmt.Errorf("%w: option length", ErrInvalidQuestionnaire)
			}
			if _, exists := seen[value]; exists {
				return fmt.Errorf("%w: duplicate question option %s", ErrInvalidQuestionnaire, value)
			}
			seen[value] = struct{}{}
		}
		if q.Type == QuestionnaireQuestionSingleChoice && q.MaxAnswers > 1 {
			return fmt.Errorf("%w: single choice max answers", ErrInvalidQuestionnaire)
		}
		if q.MaxAnswers < 0 || q.MaxAnswers > len(q.Options) {
			return fmt.Errorf("%w: max answers", ErrInvalidQuestionnaire)
		}
	default:
		if len(q.Options) != 0 || q.MaxAnswers != 0 {
			return fmt.Errorf("%w: options not allowed", ErrInvalidQuestionnaire)
		}
	}
	if q.DependsOn != nil {
		return q.DependsOn.Validate()
	}
	return nil
}

func (q QuestionnaireQuestion) EffectiveMaxAnswers() int {
	if q.Type == QuestionnaireQuestionSingleChoice {
		return 1
	}
	if q.MaxAnswers > 0 {
		return q.MaxAnswers
	}
	return len(q.Options)
}

func (q QuestionnaireQuestion) IsApplicable(answers map[string]QuestionnaireAnswer) bool {
	if q.DependsOn == nil {
		return true
	}
	answer, exists := answers[q.DependsOn.QuestionID]
	if !exists {
		return false
	}
	for _, value := range answer.Values() {
		if textutil.Contains(q.DependsOn.AllowedValues, value) {
			return true
		}
	}
	return false
}

func (q QuestionnaireQuestion) optionValues() []string {
	values := make([]string, 0, len(q.Options))
	for _, option := range q.Options {
		values = append(values, textutil.CollapseWhitespace(option.Value))
	}
	return values
}

type QuestionnaireQuestionType string

const (
	QuestionnaireQuestionSingleChoice QuestionnaireQuestionType = "single_choice"
	QuestionnaireQuestionMultiChoice  QuestionnaireQuestionType = "multi_choice"
	QuestionnaireQuestionFreeText     QuestionnaireQuestionType = "free_text"
	QuestionnaireQuestionDuration     QuestionnaireQuestionType = "duration"
	QuestionnaireQuestionNumber       QuestionnaireQuestionType = "number"
	QuestionnaireQuestionBoolean      QuestionnaireQuestionType = "boolean"
)

func (t QuestionnaireQuestionType) Validate() error {
	if slices.Contains(questionnaireQuestionTypeValues, t) {
		return nil
	}
	return fmt.Errorf("%w: question type", ErrInvalidQuestionnaire)
}

type QuestionnaireOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type QuestionCondition struct {
	QuestionID    string   `json:"questionId"`
	AllowedValues []string `json:"allowedValues"`
}

func (c QuestionCondition) Validate() error {
	if err := domain.RequireNotBlank("condition question id", c.QuestionID); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidQuestionnaireDependency, err)
	}
	if len(textutil.Unique(c.AllowedValues)) == 0 {
		return fmt.Errorf("%w: condition values", ErrInvalidQuestionnaireDependency)
	}
	return nil
}

func questionnaireFieldType(field brief.BriefFieldPath) QuestionnaireQuestionType {
	switch field {
	case "currentLevel", "targetLevel", "language", "scope.depth", "schedule.mode", "schedule.pace",
		"pedagogy.format", "pedagogy.feedbackMode":
		return QuestionnaireQuestionSingleChoice
	case "scope.requiredTechnologies", "scope.forbiddenTechnologies", "pedagogy.learningModes",
		"assessment.methods", "environment.tools":
		return QuestionnaireQuestionMultiChoice
	case "schedule.weeklyAvailabilityMinutes", "schedule.sessionDurationMinutes":
		return QuestionnaireQuestionDuration
	case "pedagogy.theoryPracticeRatio":
		return QuestionnaireQuestionNumber
	case "pedagogy.projectBased", "pedagogy.includeQuizzes", "pedagogy.includeExercises", "pedagogy.includeCodeLabs",
		"assessment.finalAssessmentRequired", "constraints.productionContext", "freshness.requiresCurrentInformation", "freshness.officialSourcesOnly":
		return QuestionnaireQuestionBoolean
	default:
		return ""
	}
}

func validateQuestionDependencies(questions map[string]QuestionnaireQuestion, indexes map[string]int, ordered []QuestionnaireQuestion, maxDepth int) error {
	for index, question := range ordered {
		if question.DependsOn == nil {
			continue
		}
		parent, exists := questions[question.DependsOn.QuestionID]
		if !exists {
			return fmt.Errorf("%w: unknown parent %s", ErrInvalidQuestionnaireDependency, question.DependsOn.QuestionID)
		}
		if parent.Type != QuestionnaireQuestionSingleChoice && parent.Type != QuestionnaireQuestionMultiChoice {
			return fmt.Errorf("%w: parent must be a choice question", ErrInvalidQuestionnaireDependency)
		}
		if indexes[question.DependsOn.QuestionID] >= index {
			return fmt.Errorf("%w: parent must precede child", ErrInvalidQuestionnaireDependency)
		}
		for _, allowedValue := range question.DependsOn.AllowedValues {
			if !textutil.Contains(parent.optionValues(), allowedValue) {
				return fmt.Errorf("%w: parent option not allowed", ErrInvalidQuestionnaireDependency)
			}
		}
		if depth, err := questionDependencyDepth(question.ID, questions, map[string]bool{}); err != nil {
			return err
		} else if depth > maxDepth {
			return fmt.Errorf("%w: depth %d", ErrQuestionnaireDepthExceeded, depth)
		}
	}
	return nil
}

func questionDependencyDepth(id string, questions map[string]QuestionnaireQuestion, visiting map[string]bool) (int, error) {
	if visiting[id] {
		return 0, ErrQuestionnaireDependencyCycle
	}
	question, exists := questions[id]
	if !exists || question.DependsOn == nil {
		return 0, nil
	}
	visiting[id] = true
	depth, err := questionDependencyDepth(question.DependsOn.QuestionID, questions, visiting)
	delete(visiting, id)
	if err != nil {
		return 0, err
	}
	return depth + 1, nil
}
