package requirements

import (
	"fmt"

	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

// Questionnaire is the only set of questions a learner answers for one request.
// It is a flat list: a question is nested by its DependsOn condition.
type Questionnaire struct {
	Questions []QuestionnaireQuestion `json:"questions"`
}

// Validate refuses a questionnaire that the learner could not answer or that
// exceeds the bounds chosen by the API.
func (q Questionnaire) Validate(policy QuestionnairePolicy) error {
	if err := policy.Validate(); err != nil {
		return err
	}
	if len(q.Questions) == 0 || len(q.Questions) > policy.MaxQuestions {
		return fmt.Errorf("%w: %d questions, at most %d", ErrInvalidQuestionnaire, len(q.Questions), policy.MaxQuestions)
	}
	questions := make(map[string]QuestionnaireQuestion, len(q.Questions))
	depths := make(map[string]int, len(q.Questions))
	roots := 0
	for _, question := range q.Questions {
		if _, exists := questions[question.ID]; exists {
			return fmt.Errorf("%w: duplicate question %s", ErrInvalidQuestionnaire, question.ID)
		}
		if err := question.Validate(policy); err != nil {
			return err
		}
		depth := 0
		if question.DependsOn == nil {
			roots++
		} else {
			// A parent precedes its children, so a cycle is impossible.
			parent, exists := questions[question.DependsOn.QuestionID]
			if !exists {
				return fmt.Errorf("%w: question %s needs an earlier parent, got %s",
					ErrInvalidQuestionnaireDependency, question.ID, question.DependsOn.QuestionID)
			}
			for _, value := range question.DependsOn.AllowedValues {
				if !textutil.Contains(parent.answerValues(), value) {
					return fmt.Errorf("%w: %s is not an answer of %s", ErrInvalidQuestionnaireDependency, value, parent.ID)
				}
			}
			if depth = depths[parent.ID] + 1; depth > policy.MaxDependencyDepth {
				return fmt.Errorf("%w: question %s has depth %d", ErrQuestionnaireDepthExceeded, question.ID, depth)
			}
		}
		questions[question.ID], depths[question.ID] = question, depth
	}
	if roots > policy.MaxRootQuestions {
		return fmt.Errorf("%w: %d root questions, at most %d", ErrInvalidQuestionnaire, roots, policy.MaxRootQuestions)
	}
	return nil
}

// ValidateAnswers checks that every visible required question has one valid
// answer and that no hidden question is answered.
func (q Questionnaire) ValidateAnswers(answers []QuestionnaireAnswer) error {
	pending := make(map[string]QuestionnaireAnswer, len(answers))
	for _, answer := range answers {
		if _, duplicate := pending[answer.QuestionID]; duplicate {
			return fmt.Errorf("%w: duplicate question %s", ErrInvalidQuestionnaireAnswer, answer.QuestionID)
		}
		pending[answer.QuestionID] = answer
	}
	accepted := make(map[string]QuestionnaireAnswer, len(answers))
	for _, question := range q.Questions {
		answer, answered := pending[question.ID]
		delete(pending, question.ID)
		visible := question.IsApplicable(accepted)
		if !answered {
			if visible && question.Required {
				return fmt.Errorf("%w: %s", ErrQuestionnaireAnswerMissing, question.ID)
			}
			continue
		}
		if !visible {
			return fmt.Errorf("%w: inactive question %s", ErrInvalidQuestionnaireAnswer, question.ID)
		}
		if err := answer.Validate(question); err != nil {
			return err
		}
		accepted[question.ID] = answer
	}
	for id := range pending {
		return fmt.Errorf("%w: unknown question %s", ErrInvalidQuestionnaireAnswer, id)
	}
	return nil
}
