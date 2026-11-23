package domain

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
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

func TestQuestionnaireQuestionValidatesTargetFieldsAndDependencies(t *testing.T) {
	t.Parallel()

	policy := DefaultQuestionnairePolicy()
	parent := QuestionnaireQuestion{
		ID:           "goal",
		TargetFields: []BriefFieldPath{"primaryGoal"},
		Type:         QuestionnaireQuestionSingleChoice,
		Question:     "Quel est votre objectif ?",
		Required:     true,
		Options: []QuestionnaireOption{
			{Value: "api", Label: "Construire une API"},
			{Value: "cli", Label: "Construire un outil CLI"},
		},
	}
	child := QuestionnaireQuestion{
		ID:           "api-context",
		TargetFields: []BriefFieldPath{"professionalContext"},
		Type:         QuestionnaireQuestionFreeText,
		Question:     "Dans quel contexte allez-vous utiliser cette API ?",
		Required:     true,
		MaxLength:    500,
		DependsOn:    &QuestionCondition{QuestionID: "goal", AllowedValues: []string{"api"}},
	}
	round := QuestionnaireRound{Questions: []QuestionnaireQuestion{parent, child}}
	if err := round.ValidatePayload(policy, nil); err != nil {
		t.Fatalf("valid dependent questionnaire rejected: %v", err)
	}

	child.TargetFields = []BriefFieldPath{"unknown.field"}
	if err := (QuestionnaireRound{Questions: []QuestionnaireQuestion{parent, child}}).ValidatePayload(policy, nil); !errors.Is(err, ErrInvalidQuestionnaire) {
		t.Fatalf("unknown target field error = %v", err)
	}
	if err := ValidateTargetBriefField("schedule.totalDurationMinutes"); !errors.Is(err, ErrInvalidQuestionnaire) {
		t.Fatalf("user-defined total duration must be rejected, error = %v", err)
	}

	child.TargetFields = []BriefFieldPath{"professionalContext"}
	child.DependsOn = &QuestionCondition{QuestionID: "missing", AllowedValues: []string{"api"}}
	if err := (QuestionnaireRound{Questions: []QuestionnaireQuestion{parent, child}}).ValidatePayload(policy, nil); !errors.Is(err, ErrInvalidQuestionnaireDependency) {
		t.Fatalf("unknown dependency error = %v", err)
	}
}

func TestScheduleConstraintsRejectFixedTotalDurationMode(t *testing.T) {
	t.Parallel()

	schedule := ScheduleConstraints{Mode: ScheduleMode("fixed"), Pace: LearningPaceStandard}
	if err := schedule.Validate(); !errors.Is(err, ErrInvalidTargetBrief) {
		t.Fatalf("fixed total-duration mode must be rejected, error = %v", err)
	}
}

func TestQuestionnaireAnswersRespectConditionalQuestionsAndTypes(t *testing.T) {
	t.Parallel()

	parent := QuestionnaireQuestion{
		ID:           "goal",
		TargetFields: []BriefFieldPath{"primaryGoal"},
		Type:         QuestionnaireQuestionSingleChoice,
		Question:     "Objectif ?",
		Required:     true,
		Options: []QuestionnaireOption{
			{Value: "api", Label: "API"},
			{Value: "cli", Label: "CLI"},
		},
	}
	child := QuestionnaireQuestion{
		ID:           "context",
		TargetFields: []BriefFieldPath{"professionalContext"},
		Type:         QuestionnaireQuestionFreeText,
		Question:     "Contexte ?",
		Required:     true,
		MaxLength:    100,
		DependsOn:    &QuestionCondition{QuestionID: "goal", AllowedValues: []string{"api"}},
	}
	round := QuestionnaireRound{Questions: []QuestionnaireQuestion{parent, child}}
	answers := []QuestionnaireAnswer{
		{QuestionID: "context", Text: stringPointer("projet professionnel")},
		{QuestionID: "goal", SelectedValues: []string{"api"}},
	}
	if err := round.ValidateAnswers(answers); err != nil {
		t.Fatalf("valid answers in reverse order rejected: %v", err)
	}

	invalid := []QuestionnaireAnswer{
		{QuestionID: "goal", Text: stringPointer("api")},
		{QuestionID: "context", Text: stringPointer("contexte")},
	}
	if err := round.ValidateAnswers(invalid); !errors.Is(err, ErrInvalidQuestionnaireAnswer) {
		t.Fatalf("invalid answer shape error = %v", err)
	}
}

func TestRequirementsSessionRejectsStaleAnalysisAndKeepsRoundHistory(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.October, 5, 12, 0, 0, 0, time.UTC)
	requestID := uuid.New()
	session, err := NewRequirementsSession(uuid.New(), requestID, DefaultQuestionnairePolicy(), now)
	if err != nil {
		t.Fatalf("new session: %v", err)
	}
	analysis := GenerationAnalysis{
		ID:                         uuid.New(),
		RequestID:                  requestID,
		Version:                    1,
		BasedOnRequirementsVersion: session.Version + 1,
		Decision:                   AnalysisDecisionAskQuestions,
		FieldsToClarify:            []BriefFieldPath{"primaryGoal"},
		RawOutput:                  []byte(`{"decision":"ask_questions"}`),
		PromptVersion:              "requirements-v2",
		CompletedAt:                now.Add(time.Minute),
	}
	update := RequirementsUpdate{
		DraftBrief:            TargetBrief{},
		MissingRequiredFields: []BriefFieldPath{"primaryGoal"},
	}
	if err := session.ApplyAnalysis(analysis, update, now.Add(time.Minute)); !errors.Is(err, ErrStaleRequirementsVersion) {
		t.Fatalf("stale analysis error = %v", err)
	}

	analysis.BasedOnRequirementsVersion = session.Version
	if err := session.ApplyAnalysis(analysis, update, now.Add(time.Minute)); err != nil {
		t.Fatalf("apply analysis: %v", err)
	}
	round := questionnaireTestRound(requestID, analysis.ID, 1, "goal", "primaryGoal", now.Add(time.Minute))
	if err := session.RegisterRound(round, now.Add(time.Minute)); err != nil {
		t.Fatalf("register round: %v", err)
	}
	if err := session.SubmitAnswers(round.ID, []QuestionnaireAnswer{{
		QuestionID: "goal",
		Text:       stringPointer("apprendre Go"),
	}}, now.Add(2*time.Minute)); err != nil {
		t.Fatalf("submit answers: %v", err)
	}
	if len(session.Rounds) != 1 || len(session.Answers) != 1 || session.Status != RequirementsCollecting {
		t.Fatalf("history was not retained: %+v", session)
	}
	if err := session.Validate(); err != nil {
		t.Fatalf("session with history is invalid: %v", err)
	}
}

func TestRequirementsSessionStopsAtAgentTurnLimit(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.October, 5, 13, 0, 0, 0, time.UTC)
	policy := DefaultQuestionnairePolicy()
	policy.MaxAgentTurns = 1
	policy.UnlimitedCollection = false
	session, err := NewRequirementsSession(uuid.New(), uuid.New(), policy, now)
	if err != nil {
		t.Fatalf("new session: %v", err)
	}
	analysis := GenerationAnalysis{
		ID:                         uuid.New(),
		RequestID:                  session.RequestID,
		Version:                    1,
		BasedOnRequirementsVersion: session.Version,
		Decision:                   AnalysisDecisionAskQuestions,
		FieldsToClarify:            []BriefFieldPath{"primaryGoal"},
		RawOutput:                  []byte(`{"decision":"ask_questions"}`),
		PromptVersion:              "requirements-v2",
		CompletedAt:                now,
	}
	if err := session.ApplyAnalysis(analysis, RequirementsUpdate{
		DraftBrief:            TargetBrief{},
		MissingRequiredFields: []BriefFieldPath{"primaryGoal"},
	}, now); err != nil {
		t.Fatalf("first analysis: %v", err)
	}
	if err := session.CanAnalyzeAt(now); !errors.Is(err, ErrQuestionnaireLimitReached) {
		t.Fatalf("agent turn limit error = %v", err)
	}
}

func TestGenerationRequestExhaustsRequirementsWithoutCallingAnotherAnalysis(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.October, 5, 14, 0, 0, 0, time.UTC)
	request, err := NewGenerationRequestAt("Apprendre Linux", "user_requirements", now)
	if err != nil {
		t.Fatalf("new generation request: %v", err)
	}
	cause := fmt.Errorf("%w: agent turns", ErrQuestionnaireLimitReached)
	if err := request.ExhaustRequirements(cause, now.Add(time.Minute)); err != nil {
		t.Fatalf("exhaust requirements: %v", err)
	}
	if request.PipelineStatus != PipelineStatusFailed || request.CompletedAt == nil || request.FailureMessage == nil {
		t.Fatalf("request lifecycle = %+v", request)
	}
	if request.RequirementsSession == nil || request.RequirementsSession.Status != RequirementsExhausted ||
		request.RequirementsSession.StopReason == nil || *request.RequirementsSession.StopReason != RequirementsStopMaxAgentTurns {
		t.Fatalf("requirements lifecycle = %+v", request.RequirementsSession)
	}
	if err := request.Validate(); err != nil {
		t.Fatalf("exhausted request is invalid: %v", err)
	}
}

func questionnaireTestRound(
	requestID uuid.UUID,
	analysisID uuid.UUID,
	sequence int,
	questionID string,
	targetField BriefFieldPath,
	now time.Time,
) QuestionnaireRound {
	return QuestionnaireRound{
		ID:               uuid.New(),
		RequestID:        requestID,
		SourceAnalysisID: analysisID,
		Sequence:         sequence,
		Version:          1,
		Questions: []QuestionnaireQuestion{{
			ID:           questionID,
			TargetFields: []BriefFieldPath{targetField},
			Type:         QuestionnaireQuestionFreeText,
			Question:     questionID + " ?",
			Required:     true,
			MaxLength:    100,
		}},
		RawOutput:     []byte(`{"questions":[{"id":"` + questionID + `"}]}`),
		PromptVersion: "requirements-v2",
		CreatedAt:     now,
	}
}

func stringPointer(value string) *string {
	return &value
}
