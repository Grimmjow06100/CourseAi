package courseai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/courseai/dto"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/errtrace"
)

var (
	ErrMissingProvider    = errors.New("LLM provider is missing")
	ErrMissingPromptStore = errors.New("prompt store is missing")
	ErrPromptNotFound     = errors.New("prompt not found")
	ErrInvalidModelOutput = invalidModelOutput{}
	ErrMissingPromptInput = errors.New("prompt input is missing")
)

type invalidModelOutput struct{}

func (invalidModelOutput) Error() string     { return "invalid model output" }
func (invalidModelOutput) ErrorCode() string { return "invalid_model_output" }
func (invalidModelOutput) Retryable() bool   { return true }

// PromptSource loads the named instructions used by the course generator.
type PromptSource interface {
	Get(name string) (string, bool)
}

// Generator prepares prompts and maps structured model output to course data.
type Generator struct {
	provider LLMProvider
	prompts  PromptSource
}

var _ contract.CourseAIGenerator = (*Generator)(nil)

func NewGenerator(provider LLMProvider, prompts PromptSource) *Generator {
	return &Generator{provider: provider, prompts: prompts}
}

func (g *Generator) AnalyzeRequirements(ctx context.Context, input contract.RequirementsAnalysisInput) (_ contract.RequirementsAnalysisOutput, err error) {
	if strings.TrimSpace(input.InitialUserPrompt) == "" {
		return contract.RequirementsAnalysisOutput{}, ErrMissingPromptInput
	}
	if err := input.Session.Validate(); err != nil {
		return contract.RequirementsAnalysisOutput{}, err
	}
	payload, err := dto.RequirementsPromptInput(input)
	if err != nil {
		return contract.RequirementsAnalysisOutput{}, err
	}
	raw, err := g.callStructuredJSON(ctx, "analysis", payload, AnalysisSchemaName, analysisSchemaForSession(input.Session))
	if err != nil {
		return contract.RequirementsAnalysisOutput{}, err
	}

	finishValidation := observeOutputValidation(ctx, AnalysisSchemaName)
	defer func() { finishValidation(err) }()
	var response dto.RequirementsAnalysisResponse
	if err := json.Unmarshal(raw, &response); err != nil {
		return contract.RequirementsAnalysisOutput{}, fmt.Errorf("%w: analysis json: %v", ErrInvalidModelOutput, err)
	}
	output, err := response.ToContract(raw)
	if err != nil {
		return contract.RequirementsAnalysisOutput{}, err
	}
	if err := validateAnalysisOutput(output); err != nil {
		// The model may produce a consistent brief on the next attempt.
		return contract.RequirementsAnalysisOutput{}, fmt.Errorf("%w: %w", ErrInvalidModelOutput, err)
	}
	return output, nil
}

// validateAnalysisOutput applies the domain rules of the target brief to one
// analysis turn: a draft must be coherent, and a brief proposed for
// confirmation must be complete. Questionnaire budgets stay with the API.
func validateAnalysisOutput(output contract.RequirementsAnalysisOutput) error {
	if err := output.Decision.Validate(); err != nil {
		return err
	}
	for _, proposal := range output.ProposedChanges {
		if err := proposal.Validate(); err != nil {
			return err
		}
	}
	for _, field := range output.FieldsToClarify {
		if err := field.Validate(); err != nil {
			return err
		}
	}
	hasReason := output.OutOfScopeReason != nil && strings.TrimSpace(*output.OutOfScopeReason) != ""
	switch output.Decision {
	case domain.AnalysisDecisionAskQuestions:
		if len(output.FieldsToClarify) == 0 || output.Questionnaire == nil || hasReason {
			return fmt.Errorf("%w: ask_questions state", domain.ErrInvalidGenerationAnalysis)
		}
	case domain.AnalysisDecisionReadyForConfirmation:
		if len(output.FieldsToClarify) > 0 || hasReason {
			return fmt.Errorf("%w: ready_for_confirmation state", domain.ErrInvalidGenerationAnalysis)
		}
	case domain.AnalysisDecisionOutOfScope:
		if !hasReason || len(output.FieldsToClarify) > 0 {
			return fmt.Errorf("%w: out_of_scope state", domain.ErrInvalidGenerationAnalysis)
		}
	}
	return output.Update.Validate(output.Decision)
}

// validateConfirmedBrief refuses to build a course from a brief that the
// user did not confirm or that does not meet the complete brief contract.
func validateConfirmedBrief(brief domain.TargetBrief) error {
	if brief.ConfirmedAt == nil || !brief.Resolution.ConfirmedByUser {
		return fmt.Errorf("%w: brief is not confirmed", domain.ErrGenerationBriefIncomplete)
	}
	return brief.ValidateComplete()
}

func (g *Generator) GenerateArchitecture(ctx context.Context, input contract.ArchitectureInput) (_ contract.ArchitectureOutput, err error) {
	if err := validateConfirmedBrief(input.Brief); err != nil {
		return contract.ArchitectureOutput{}, err
	}
	payload := dto.ArchitecturePromptInputFromContract(input)
	raw, err := g.callStructuredJSON(ctx, "architecture", payload, ArchitectureSchemaName, architectureSchema())
	if err != nil {
		return contract.ArchitectureOutput{}, err
	}

	finishValidation := observeOutputValidation(ctx, ArchitectureSchemaName)
	defer func() { finishValidation(err) }()
	var response dto.ArchitectureResponse
	if err := json.Unmarshal(raw, &response); err != nil {
		return contract.ArchitectureOutput{}, fmt.Errorf("%w: architecture json: %v", ErrInvalidModelOutput, err)
	}

	course, err := response.ToDomain(input)
	if err != nil {
		return contract.ArchitectureOutput{}, err
	}

	return contract.ArchitectureOutput{Course: course, Raw: raw}, nil
}

func (g *Generator) GenerateLessonPlan(ctx context.Context, input contract.LessonPlanInput) (_ contract.LessonPlanOutput, err error) {
	payload := dto.LessonPlanPromptInputFromDomain(input.Course, input.Module)
	raw, err := g.callStructuredJSON(ctx, "lessons", payload, LessonPlanSchemaName, lessonsSchema())
	if err != nil {
		return contract.LessonPlanOutput{}, err
	}

	finishValidation := observeOutputValidation(ctx, LessonPlanSchemaName)
	defer func() { finishValidation(err) }()
	var response dto.LessonsResponse
	if err := json.Unmarshal(raw, &response); err != nil {
		return contract.LessonPlanOutput{}, fmt.Errorf("%w: lessons json: %v", ErrInvalidModelOutput, err)
	}

	lessons, err := response.ToDomain(input.Module.ID)
	if err != nil {
		return contract.LessonPlanOutput{}, err
	}

	return contract.LessonPlanOutput{Lessons: lessons, Raw: raw}, nil
}

func (g *Generator) GenerateLessonContent(ctx context.Context, input contract.LessonContentInput) (_ contract.LessonContentOutput, err error) {
	payload := dto.LessonContentPromptInputFromDomain(input.Course, input.Module, input.Lesson)
	raw, err := g.callStructuredJSON(ctx, "lesson-content", payload, LessonContentSchemaName, lessonContentSchema())
	if err != nil {
		return contract.LessonContentOutput{}, err
	}

	finishValidation := observeOutputValidation(ctx, LessonContentSchemaName)
	defer func() { finishValidation(err) }()
	var response dto.LessonContentResponse
	if err := json.Unmarshal(raw, &response); err != nil {
		return contract.LessonContentOutput{}, fmt.Errorf("%w: lesson content json: %v", ErrInvalidModelOutput, err)
	}

	content := strings.TrimSpace(response.ContentMarkdown)
	if content == "" {
		return contract.LessonContentOutput{}, fmt.Errorf("%w: contentMarkdown is blank", ErrInvalidModelOutput)
	}

	exercises, err := response.ExercisesToDomain(input.Lesson.ID)
	if err != nil {
		return contract.LessonContentOutput{}, fmt.Errorf("%w: exercises: %v", ErrInvalidModelOutput, err)
	}
	quizzes, err := response.QuizzesToDomain(input.Lesson.ID)
	if err != nil {
		return contract.LessonContentOutput{}, fmt.Errorf("%w: quizzes: %v", ErrInvalidModelOutput, err)
	}
	if err := domain.ValidateLessonActivitiesForType(input.Lesson.Type, exercises, quizzes); err != nil {
		return contract.LessonContentOutput{}, fmt.Errorf("%w: activity policy: %v", ErrInvalidModelOutput, err)
	}

	lesson := input.Lesson
	if err := lesson.AttachContent(content); err != nil {
		return contract.LessonContentOutput{}, err
	}
	lesson.Exercises = exercises
	lesson.Quizzes = quizzes

	return contract.LessonContentOutput{
		Lesson:          lesson,
		ContentMarkdown: content,
		Exercises:       exercises,
		Quizzes:         quizzes,
		Raw:             raw,
	}, nil
}

func (g *Generator) callStructuredJSON(ctx context.Context, promptName string, payload any, schemaName string, schema map[string]any) (json.RawMessage, error) {
	if g == nil || g.provider == nil {
		return nil, errtrace.Capture(ErrMissingProvider)
	}
	if g.prompts == nil {
		return nil, errtrace.Capture(ErrMissingPromptStore)
	}
	prompt, ok := g.prompts.Get(promptName)
	if !ok || strings.TrimSpace(prompt) == "" {
		return nil, errtrace.Capture(fmt.Errorf("%w: %s", ErrPromptNotFound, promptName))
	}
	input, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, errtrace.Wrap(err, "marshal prompt payload")
	}
	return g.provider.GenerateStructured(ctx, StructuredRequest{
		PromptName: promptName, Instructions: prompt, Input: input,
		SchemaName: schemaName, Schema: schema,
	})
}
