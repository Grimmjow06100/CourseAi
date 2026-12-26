package requirements

import "errors"

var (
	ErrInvalidAnalysis                = errors.New("invalid requirements analysis")
	ErrInvalidQuestionnaire           = errors.New("invalid questionnaire")
	ErrInvalidQuestionnaireAnswer     = errors.New("invalid questionnaire answer")
	ErrQuestionnaireAnswerMissing     = errors.New("a required questionnaire answer is missing")
	ErrInvalidQuestionnairePolicy     = errors.New("invalid questionnaire policy")
	ErrInvalidQuestionnaireDependency = errors.New("invalid questionnaire dependency")
	ErrQuestionnaireDepthExceeded     = errors.New("questionnaire dependency depth exceeded")
	ErrAnswerIgnored                  = errors.New("the final brief ignores a questionnaire answer")
)
