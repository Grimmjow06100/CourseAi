package courseai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Grimmjow06100/course-ai/backend/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/course"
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

// exhaustedAttempts stops the automatic retries of a lesson that the model could
// not correct. The learner can still ask for a new generation.
type exhaustedAttempts struct{ cause error }

func (e exhaustedAttempts) Error() string     { return e.cause.Error() }
func (e exhaustedAttempts) Unwrap() error     { return e.cause }
func (e exhaustedAttempts) ErrorCode() string { return ErrInvalidModelOutput.ErrorCode() }
func (e exhaustedAttempts) Retryable() bool   { return false }

// lessonContentAttempts includes the informed retry.
const lessonContentAttempts = 2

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

// call describes one structured invocation. Sections replace the placeholders
// of the prompt file.
type call struct {
	prompt     string
	sections   map[string]string
	payload    any
	schemaName string
	schema     map[string]any
}

func (g *Generator) ProposeBriefQuestionnaire(ctx context.Context, input contract.BriefQuestionnaireInput) (contract.BriefOutput, error) {
	if strings.TrimSpace(input.InitialUserPrompt) == "" {
		return contract.BriefOutput{}, ErrMissingPromptInput
	}
	if err := input.Policy.Validate(); err != nil {
		return contract.BriefOutput{}, err
	}
	return generate(ctx, g, call{
		prompt:     "brief-questionnaire",
		sections:   map[string]string{vocabularySection: briefVocabulary(), policySection: questionnaireBounds(input.Policy)},
		payload:    map[string]string{"initialUserPrompt": input.InitialUserPrompt},
		schemaName: BriefQuestionnaireSchemaName, schema: briefQuestionnaireSchema(input.Policy),
	}, func(_ context.Context, response dto.BriefQuestionnaireResponse, raw json.RawMessage) (contract.BriefOutput, error) {
		output := response.ToContract(raw)
		return output, validateBriefQuestionnaire(output, input.Policy)
	})
}

func (g *Generator) FinalizeBrief(ctx context.Context, input contract.BriefFinalizeInput) (contract.BriefOutput, error) {
	if strings.TrimSpace(input.InitialUserPrompt) == "" {
		return contract.BriefOutput{}, ErrMissingPromptInput
	}
	if err := input.Questionnaire.ValidateAnswers(input.Answers); err != nil {
		return contract.BriefOutput{}, err
	}
	return generate(ctx, g, call{
		prompt:   "brief-finalize",
		sections: map[string]string{vocabularySection: briefVocabulary()}, payload: input,
		schemaName: BriefFinalizeSchemaName, schema: briefFinalizeSchema(),
	}, func(_ context.Context, response dto.BriefFinalizeResponse, raw json.RawMessage) (contract.BriefOutput, error) {
		output := response.ToContract(raw)
		output.Deductions = input.Questionnaire.Deductions(output.Deductions, input.Answers)
		return output, validateFinalBrief(output, input)
	})
}

func (g *Generator) GenerateArchitecture(ctx context.Context, input contract.ArchitectureInput) (contract.ArchitectureOutput, error) {
	if err := validateConfirmedBrief(input.Brief); err != nil {
		return contract.ArchitectureOutput{}, err
	}
	return generate(ctx, g, call{
		prompt: "architecture", payload: map[string]any{"brief": input.Brief},
		schemaName: ArchitectureSchemaName, schema: architectureSchema(),
	}, func(_ context.Context, response dto.ArchitectureResponse, raw json.RawMessage) (contract.ArchitectureOutput, error) {
		generated, err := response.ToDomain(input)
		return contract.ArchitectureOutput{Course: generated, Raw: raw}, err
	})
}

func (g *Generator) GenerateLessonPlan(ctx context.Context, input contract.LessonPlanInput) (contract.LessonPlanOutput, error) {
	return generate(ctx, g, call{
		prompt: "lessons", payload: input, schemaName: LessonPlanSchemaName, schema: lessonPlanSchema(),
	}, func(_ context.Context, response dto.LessonPlanResponse, raw json.RawMessage) (contract.LessonPlanOutput, error) {
		return contract.LessonPlanOutput{Lessons: response.Lessons, Raw: raw}, course.ValidateLessonPlan(response.Lessons)
	})
}

// GenerateLessonContent asks the model again once when its lesson breaks a rule,
// with the located errors. Provider failures keep their own retry policy.
func (g *Generator) GenerateLessonContent(ctx context.Context, input contract.LessonContentInput) (contract.LessonContentOutput, error) {
	if err := input.Catalog.Validate(); err != nil {
		return contract.LessonContentOutput{}, err
	}
	if err := input.QuestionRange.Validate(); err != nil {
		return contract.LessonContentOutput{}, err
	}
	sections := map[string]string{componentsSection: catalogInstructions(input.Catalog)}
	var previousErrors []string
	for attempt := 1; ; attempt++ {
		output, err := generate(ctx, g, call{
			prompt: "lesson-content", sections: sections, payload: dto.LessonContentPromptInputFrom(input, previousErrors),
			schemaName: LessonContentSchemaName, schema: lessonContentSchema(input.QuestionRange),
		}, func(ctx context.Context, response dto.LessonContentResponse, raw json.RawMessage) (contract.LessonContentOutput, error) {
			return lessonContent(ctx, attempt, input, response, raw)
		})
		if err == nil || !errors.Is(err, ErrInvalidModelOutput) {
			return output, err
		}
		if attempt == lessonContentAttempts {
			return contract.LessonContentOutput{}, exhaustedAttempts{cause: err}
		}
		previousErrors = correctionHints(err)
	}
}

func lessonContent(ctx context.Context, attempt int, input contract.LessonContentInput, response dto.LessonContentResponse, raw json.RawMessage) (contract.LessonContentOutput, error) {
	content, fixes := course.NormalizeLessonMDX(response.ContentMDX, input.Catalog)
	mdxErr := course.ValidateLessonMDX(content, input.Catalog)
	observeLessonMDX(ctx, attempt, input.Catalog, response.ContentMDX, content, fixes, mdxErr)
	quiz := response.Quiz.ToDomain()
	output := contract.LessonContentOutput{ContentMDX: content, EstimatedMinutes: response.EstimatedMinutes,
		KeyTakeaways: response.KeyTakeaways, Quiz: quiz, Raw: raw}
	return output, errors.Join(mdxErr, course.ValidateLessonMetadata(response.EstimatedMinutes, response.KeyTakeaways),
		quiz.Validate(input.QuestionRange), quiz.ValidateNotIn(content))
}

// correctionHints lists every broken rule, one per entry.
func correctionHints(err error) []string {
	hints := []string{}
	var broken course.MDXErrors
	if errors.As(err, &broken) {
		for _, item := range broken {
			hints = append(hints, item.Error())
		}
	}
	for _, line := range strings.Split(err.Error(), "\n") {
		if len(broken) == 0 || !strings.Contains(line, broken.Error()) {
			hints = append(hints, line)
		}
	}
	return hints
}

func (g *Generator) GenerateModuleQuiz(ctx context.Context, input contract.QuizInput) (contract.QuizOutput, error) {
	return g.generateQuiz(ctx, "module-quiz", ModuleQuizSchemaName, input)
}

func (g *Generator) GenerateCourseQuiz(ctx context.Context, input contract.QuizInput) (contract.QuizOutput, error) {
	return g.generateQuiz(ctx, "course-quiz", CourseQuizSchemaName, input)
}

func (g *Generator) generateQuiz(ctx context.Context, prompt, schemaName string, input contract.QuizInput) (contract.QuizOutput, error) {
	if err := input.QuestionRange.Validate(); err != nil {
		return contract.QuizOutput{}, err
	}
	payload := dto.QuizPromptInputFrom(input)
	if len(payload.Refs()) == 0 {
		return contract.QuizOutput{}, ErrMissingPromptInput
	}
	return generate(ctx, g, call{
		prompt: prompt, payload: payload, schemaName: schemaName, schema: quizSchema(input.QuestionRange, payload.Refs()),
	}, func(_ context.Context, response dto.QuizResponse, raw json.RawMessage) (contract.QuizOutput, error) {
		quiz := response.ToDomain(payload)
		return contract.QuizOutput{Quiz: quiz, Raw: raw},
			errors.Join(quiz.Validate(input.QuestionRange), quiz.ValidateSources(payload.Groups()))
	})
}

// generate calls the model, decodes its response and applies the domain rules.
// The model may satisfy them on the next attempt, so every error is retryable.
func generate[R, O any](ctx context.Context, g *Generator, request call, convert func(context.Context, R, json.RawMessage) (O, error)) (O, error) {
	var none O
	raw, err := g.callStructuredJSON(ctx, request)
	if err != nil {
		return none, err
	}
	ctx, finishValidation := observeOutputValidation(ctx, request.schemaName)
	var response R
	var output O
	if err = json.Unmarshal(raw, &response); err == nil {
		output, err = convert(ctx, response, raw)
	}
	finishValidation(err)
	if err != nil {
		return none, fmt.Errorf("%w: %s: %w", ErrInvalidModelOutput, request.schemaName, err)
	}
	return output, nil
}

func (g *Generator) callStructuredJSON(ctx context.Context, request call) (json.RawMessage, error) {
	if g == nil || g.provider == nil {
		return nil, errtrace.Capture(ErrMissingProvider)
	}
	if g.prompts == nil {
		return nil, errtrace.Capture(ErrMissingPromptStore)
	}
	prompt, ok := g.prompts.Get(request.prompt)
	if !ok || strings.TrimSpace(prompt) == "" {
		return nil, errtrace.Capture(fmt.Errorf("%w: %s", ErrPromptNotFound, request.prompt))
	}
	for placeholder, section := range request.sections {
		prompt = strings.ReplaceAll(prompt, placeholder, section)
	}
	input, err := json.MarshalIndent(request.payload, "", "  ")
	if err != nil {
		return nil, errtrace.Wrap(err, "marshal prompt payload")
	}
	return g.provider.GenerateStructured(ctx, StructuredRequest{
		PromptName: request.prompt, Instructions: prompt, Input: input,
		SchemaName: request.schemaName, Schema: request.schema,
	})
}
