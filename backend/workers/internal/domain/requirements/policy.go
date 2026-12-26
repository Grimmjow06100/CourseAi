package requirements

import "fmt"

// QuestionnairePolicy holds the bounds of the single questionnaire. The API
// configures them and sends them with each job.
type QuestionnairePolicy struct {
	MaxRootQuestions      int `json:"maxRootQuestions"`
	MaxQuestions          int `json:"maxQuestions"`
	MaxDependencyDepth    int `json:"maxDependencyDepth"`
	MaxOptionsPerQuestion int `json:"maxOptionsPerQuestion"`
	MaxQuestionLength     int `json:"maxQuestionLength"`
	MaxOptionLength       int `json:"maxOptionLength"`
}

func (p QuestionnairePolicy) Validate() error {
	for _, limit := range []struct {
		name           string
		value, minimum int
	}{
		{"root questions", p.MaxRootQuestions, 1},
		{"questions", p.MaxQuestions, p.MaxRootQuestions},
		{"dependency depth", p.MaxDependencyDepth, 0},
		{"options per question", p.MaxOptionsPerQuestion, 2},
		{"question length", p.MaxQuestionLength, 1},
		{"option length", p.MaxOptionLength, 1},
	} {
		if limit.value < limit.minimum {
			return fmt.Errorf("%w: %s", ErrInvalidQuestionnairePolicy, limit.name)
		}
	}
	return nil
}
