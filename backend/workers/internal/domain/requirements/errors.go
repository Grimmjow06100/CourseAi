package requirements

import "errors"

var (
	ErrInvalidGenerationAnalysis      = errors.New("invalid generation analysis")
	ErrInvalidRequirementsSession     = errors.New("invalid requirements session")
	ErrInvalidQuestionnaire           = errors.New("invalid questionnaire")
	ErrInvalidQuestionnaireAnswer     = errors.New("invalid questionnaire answer")
	ErrQuestionnaireAnswerMissing     = errors.New("a required questionnaire answer is missing")
	ErrInvalidQuestionnairePolicy     = errors.New("invalid questionnaire policy")
	ErrInvalidQuestionnaireDependency = errors.New("invalid questionnaire dependency")
	ErrQuestionnaireDependencyCycle   = errors.New("questionnaire dependency cycle")
	ErrQuestionnaireDepthExceeded     = errors.New("questionnaire dependency depth exceeded")
	ErrQuestionnaireLimitReached      = errors.New("questionnaire limit reached")
)
