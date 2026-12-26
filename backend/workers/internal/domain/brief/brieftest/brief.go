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
		Version:      1,
		ConfirmedAt:  &confirmedAt,
		Title:        "Le terminal Linux en pratique",
		Synopsis:     "Se repérer dans le système de fichiers depuis le terminal.",
		Subject:      "Terminal Linux",
		Language:     brief.CourseLanguageFR,
		CurrentLevel: brief.LevelBeginner,
		TargetLevel:  brief.LevelIntermediate,
		Goals:        []string{"Se repérer dans le système de fichiers"},
		Learner:      brief.LearnerProfile{Audience: &audience},
		Scope:        brief.ScopeDefinition{IncludedTopics: []string{"Navigation"}, Depth: brief.ScopeDepthPractical},
		Assessment:   brief.AssessmentDefinition{SuccessCriteria: []string{"Retrouver un fichier"}},
		Resolution:   brief.BriefResolution{ConfirmedByUser: true},
	}
}
