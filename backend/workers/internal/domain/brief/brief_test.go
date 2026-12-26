package brief

import (
	"errors"
	"testing"
)

func completeBrief() TargetBrief {
	audience := "Développeurs backend"
	return TargetBrief{
		Title: "Go pour le backend", Synopsis: "Construire un service Go maintenable.", Subject: "Développement backend en Go",
		Language: CourseLanguageFR, CurrentLevel: LevelBeginner, TargetLevel: LevelIntermediate,
		Goals:      []string{"Construire une API HTTP"},
		Learner:    LearnerProfile{Audience: &audience},
		Scope:      ScopeDefinition{IncludedTopics: []string{"HTTP", "tests"}, Depth: ScopeDepthProfessional},
		Assessment: AssessmentDefinition{SuccessCriteria: []string{"Une API testée est livrée"}},
	}
}

func TestTargetBriefValidateCompleteAcceptsTheMinimalBrief(t *testing.T) {
	if err := completeBrief().ValidateComplete(); err != nil {
		t.Fatalf("valid complete brief rejected: %v", err)
	}
}

func TestTargetBriefValidateCompleteRequiresEveryMandatoryField(t *testing.T) {
	for name, remove := range map[string]func(*TargetBrief){
		"title":            func(b *TargetBrief) { b.Title = " " },
		"synopsis":         func(b *TargetBrief) { b.Synopsis = "" },
		"subject":          func(b *TargetBrief) { b.Subject = "" },
		"language":         func(b *TargetBrief) { b.Language = "" },
		"current level":    func(b *TargetBrief) { b.CurrentLevel = "" },
		"unknown level":    func(b *TargetBrief) { b.TargetLevel = LevelUnknown },
		"level regression": func(b *TargetBrief) { b.CurrentLevel = LevelExpert },
		"goals":            func(b *TargetBrief) { b.Goals = []string{" "} },
		"audience":         func(b *TargetBrief) { b.Learner.Audience = nil },
		"depth":            func(b *TargetBrief) { b.Scope.Depth = "" },
		"success criteria": func(b *TargetBrief) { b.Assessment.SuccessCriteria = nil },
		"certification":    func(b *TargetBrief) { b.Assessment.Certification = &CertificationTarget{} },
	} {
		t.Run(name, func(t *testing.T) {
			candidate := completeBrief()
			remove(&candidate)
			if err := candidate.ValidateComplete(); !errors.Is(err, ErrInvalidTargetBrief) {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func TestDiagnosticAllowsAnUnknownLevel(t *testing.T) {
	candidate := completeBrief()
	candidate.CurrentLevel = LevelUnknown
	candidate.Resolution.NeedsDiagnostic = true
	if err := candidate.ValidateComplete(); err != nil {
		t.Fatalf("brief with a diagnostic rejected: %v", err)
	}
}

func TestFieldPathsMustBeCanonical(t *testing.T) {
	for _, path := range []BriefFieldPath{"", " currentLevel", "unknown.field", "primaryGoal", "schedule.mode"} {
		if err := path.Validate(); !errors.Is(err, ErrInvalidFieldPath) {
			t.Errorf("path %q error = %v", path, err)
		}
	}
}
