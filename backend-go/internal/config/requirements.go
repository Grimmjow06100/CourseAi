package config

import (
	"time"

	"github.com/Grimmjow06100/course-ai/backend-go/internal/domain"
)

// RequirementsConfig is read by the API when it creates a collection session.
// The worker uses the persisted policy, independently of its local environment.
type RequirementsConfig struct {
	LimitsEnabled             bool          `env:"REQUIREMENTS_LIMITS_ENABLED" envDefault:"false"`
	MaxForms                  int           `env:"REQUIREMENTS_MAX_FORMS" envDefault:"3"`
	MaxQuestionsPerForm       int           `env:"REQUIREMENTS_MAX_QUESTIONS_PER_FORM" envDefault:"4"`
	MaxQuestionsTotal         int           `env:"REQUIREMENTS_MAX_QUESTIONS_TOTAL" envDefault:"10"`
	MaxRequiredQuestionsTotal int           `env:"REQUIREMENTS_MAX_REQUIRED_QUESTIONS" envDefault:"8"`
	MaxOptionalQuestionsTotal int           `env:"REQUIREMENTS_MAX_OPTIONAL_QUESTIONS" envDefault:"2"`
	MaxAgentTurns             int           `env:"REQUIREMENTS_MAX_ANALYSES" envDefault:"4"`
	MaxCollectionTime         time.Duration `env:"REQUIREMENTS_MAX_COLLECTION_TIME" envDefault:"30m"`
}

func (c RequirementsConfig) Policy() domain.QuestionnairePolicy {
	p := domain.DefaultQuestionnairePolicy()
	p.UnlimitedCollection = !c.LimitsEnabled
	if c.LimitsEnabled {
		p.MaxForms = c.MaxForms
		p.MaxQuestionsPerForm = c.MaxQuestionsPerForm
		p.MaxQuestionsTotal = c.MaxQuestionsTotal
		p.MaxRequiredQuestionsTotal = c.MaxRequiredQuestionsTotal
		p.MaxOptionalQuestionsTotal = c.MaxOptionalQuestionsTotal
		p.MaxAgentTurns = c.MaxAgentTurns
		p.MaxCollectionTime = c.MaxCollectionTime
	}
	return p
}
