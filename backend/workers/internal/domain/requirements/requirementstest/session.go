// Package requirementstest provides valid requirements values for tests of other packages.
package requirementstest

import (
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
	"github.com/google/uuid"
)

// Policy returns the questionnaire policy the API sends by default.
func Policy() requirements.QuestionnairePolicy {
	return requirements.QuestionnairePolicy{
		Version:                   "v2",
		UnlimitedCollection:       true,
		MaxForms:                  3,
		MaxQuestionsPerForm:       4,
		MaxQuestionsTotal:         10,
		MaxRequiredQuestionsTotal: 8,
		MaxOptionalQuestionsTotal: 2,
		MaxAgentTurns:             4,
		MaxCollectionTime:         30 * time.Minute,
		MaxDependencyDepth:        2,
		MaxOptionsPerQuestion:     5,
		MaxQuestionLength:         300,
		MaxOptionLength:           150,
		MaxAnswerLength:           2000,
	}
}

// Session returns a session that has not been analyzed yet.
func Session(now time.Time) requirements.RequirementsSession {
	return requirements.RequirementsSession{
		ID:        uuid.New(),
		RequestID: uuid.New(),
		Version:   1,
		Policy:    Policy(),
		Status:    requirements.RequirementsCollecting,
		Usage:     requirements.QuestionnaireUsage{StartedAt: now, LastActivityAt: now},
		CreatedAt: now,
		UpdatedAt: now,
	}
}
