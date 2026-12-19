// Package domaintest provides valid domain values for tests of other packages.
package domaintest

import (
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
)

// ConfirmedBrief returns a complete brief that the user has confirmed.
func ConfirmedBrief() domain.TargetBrief {
	audience := "Apprenants en informatique"
	confirmedAt := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	return domain.TargetBrief{
		Version:        1,
		ConfirmedAt:    &confirmedAt,
		Title:          "Le terminal Linux en pratique",
		Synopsis:       "Se repérer dans le système de fichiers depuis le terminal.",
		Subject:        "Terminal Linux",
		CurrentLevel:   domain.LevelBeginner,
		TargetLevel:    domain.LevelIntermediate,
		Goals:          []string{"Se repérer dans le système de fichiers"},
		PrimaryGoal:    "Se repérer dans le système de fichiers",
		Language:       domain.CourseLanguageFR,
		TargetAudience: &audience,
		Scope:          domain.ScopeDefinition{IncludedTopics: []string{"Navigation"}, Depth: domain.ScopeDepthPractical},
		Schedule:       domain.ScheduleConstraints{Mode: domain.ScheduleModeFlexible, Pace: domain.LearningPaceStandard},
		Pedagogy:       domain.PedagogyPreferences{Format: domain.LearningFormatBalanced, FeedbackMode: domain.FeedbackImmediate},
		Assessment: domain.AssessmentDefinition{
			Methods:         []domain.AssessmentMethod{domain.AssessmentQuiz},
			SuccessCriteria: []string{"Retrouver un fichier"},
		},
		Resolution: domain.BriefResolution{ConfirmedByUser: true},
	}
}
