// Package brieftest provides valid domain values for tests of other packages.
package brieftest

import (
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
)

// ConfirmedBrief returns a complete brief that the user has confirmed.
func ConfirmedBrief() brief.TargetBrief {
	audience := "Apprenants en informatique"
	confirmedAt := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	return brief.TargetBrief{
		Version:        1,
		ConfirmedAt:    &confirmedAt,
		Title:          "Le terminal Linux en pratique",
		Synopsis:       "Se repérer dans le système de fichiers depuis le terminal.",
		Subject:        "Terminal Linux",
		CurrentLevel:   brief.LevelBeginner,
		TargetLevel:    brief.LevelIntermediate,
		Goals:          []string{"Se repérer dans le système de fichiers"},
		PrimaryGoal:    "Se repérer dans le système de fichiers",
		Language:       brief.CourseLanguageFR,
		TargetAudience: &audience,
		Scope:          brief.ScopeDefinition{IncludedTopics: []string{"Navigation"}, Depth: brief.ScopeDepthPractical},
		Schedule:       brief.ScheduleConstraints{Mode: brief.ScheduleModeFlexible, Pace: brief.LearningPaceStandard},
		Pedagogy:       brief.PedagogyPreferences{Format: brief.LearningFormatBalanced, FeedbackMode: brief.FeedbackImmediate},
		Assessment: brief.AssessmentDefinition{
			Methods:         []brief.AssessmentMethod{brief.AssessmentQuiz},
			SuccessCriteria: []string{"Retrouver un fichier"},
		},
		Resolution: brief.BriefResolution{ConfirmedByUser: true},
	}
}
