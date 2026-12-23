package brief

import (
	"errors"
	"testing"
)

func TestTargetBriefValidateCompleteRequiresFeasibleTrainingContext(t *testing.T) {
	t.Parallel()

	targetAudience := "Developers backend"
	os := "Linux"
	brief := TargetBrief{
		Title:          "Go pour le backend",
		Synopsis:       "Construire un service Go maintenable.",
		Subject:        "Developpement backend en Go",
		CurrentLevel:   LevelBeginner,
		TargetLevel:    LevelIntermediate,
		Goals:          []string{"Construire une API HTTP"},
		Language:       CourseLanguageFR,
		TargetAudience: &targetAudience,
		Scope: ScopeDefinition{
			IncludedTopics: []string{"HTTP", "tests"},
			Depth:          ScopeDepthProfessional,
		},
		Schedule: ScheduleConstraints{
			Mode: ScheduleModeFlexible,
			Pace: LearningPaceStandard,
		},
		Pedagogy: PedagogyPreferences{
			Format:           LearningFormatPractice,
			IncludeExercises: true,
			IncludeCodeLabs:  true,
			FeedbackMode:     FeedbackOnDemand,
		},
		Environment: &TechnicalEnvironment{OperatingSystem: &os},
		Assessment: AssessmentDefinition{
			Methods:         []AssessmentMethod{AssessmentExercise},
			SuccessCriteria: []string{"Une API testee est livree"},
		},
	}

	if err := brief.ValidateComplete(); err != nil {
		t.Fatalf("valid complete brief rejected: %v", err)
	}

	brief.CurrentLevel = LevelIntermediate
	brief.TargetLevel = LevelBeginner
	if err := brief.ValidateComplete(); !errors.Is(err, ErrInvalidTargetBrief) {
		t.Fatalf("backward level progression error = %v", err)
	}

	brief.CurrentLevel = LevelBeginner
	brief.TargetLevel = LevelIntermediate
	brief.Environment = nil
	if err := brief.ValidateComplete(); !errors.Is(err, ErrInvalidTargetBrief) {
		t.Fatalf("missing environment error = %v", err)
	}
}

func TestScheduleConstraintsRejectFixedTotalDurationMode(t *testing.T) {
	t.Parallel()

	schedule := ScheduleConstraints{Mode: ScheduleMode("fixed"), Pace: LearningPaceStandard}
	if err := schedule.Validate(); !errors.Is(err, ErrInvalidTargetBrief) {
		t.Fatalf("fixed total-duration mode must be rejected, error = %v", err)
	}
}

func TestFieldPathsMustBeCanonical(t *testing.T) {
	for _, path := range []BriefFieldPath{"", " currentLevel", "unknown.field", "schedule.totalDurationMinutes"} {
		if err := path.Validate(); !errors.Is(err, ErrInvalidFieldPath) {
			t.Errorf("path %q error = %v", path, err)
		}
	}
}
