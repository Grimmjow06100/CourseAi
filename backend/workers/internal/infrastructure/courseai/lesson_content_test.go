package courseai

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	"github.com/Grimmjow06100/course-ai/backend/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/course"
)

const corpus = "../../domain/course/testdata/mdx"

func lessonInput(t *testing.T) contract.LessonContentInput {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(corpus, "catalog.v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	input := contract.LessonContentInput{Lesson: course.Lesson{Order: 1, Title: "Droits"}, QuestionRange: course.QuestionRange{Min: 1, Max: 2},
		Lessons: []contract.OutlineEntry{{Order: 1, Title: "Droits"}, {Order: 2, Title: "Processus"}}}
	if err := json.Unmarshal(raw, &input.Catalog); err != nil {
		t.Fatal(err)
	}
	return input
}

func validLesson(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(corpus, "valid", "linux-permissions.mdx"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(strings.ReplaceAll(string(raw), "\r\n", "\n"))
}

func lessonResponse(content string) map[string]any {
	question := sourcedQuestions("M1L1")["questions"].([]any)[0].(map[string]any)
	delete(question, "sourceLesson")
	return map[string]any{"contentMdx": content, "estimatedMinutes": 12, "keyTakeaways": []string{"Un.", "Deux.", "Trois."},
		"quiz": map[string]any{"questions": []any{question}}}
}

func TestLessonIsNormalizedBeforeItsValidation(t *testing.T) {
	generator, requests := scripted(t, lessonResponse(validLesson(t)+"\n\nUn ensemble vide {} suffit."))
	output, err := generator.GenerateLessonContent(t.Context(), lessonInput(t))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(output.ContentMDX, `\{\} suffit.`) || output.Quiz.Questions[0].Order != 1 || output.EstimatedMinutes != 12 {
		t.Fatalf("output = %+v", output)
	}
	request := (*requests)[0]
	if !strings.Contains(request.Instructions, "### Callout") || strings.Contains(request.Instructions, "{{") {
		t.Fatalf("instructions do not contain the catalog: %s", request.Instructions)
	}
	if input := string(request.Input); strings.Contains(input, "codeLanguages") || strings.Contains(input, "previousErrors") || !strings.Contains(input, "Processus") {
		t.Fatalf("input = %s", input)
	}
}

func TestInvalidLessonIsRetriedOnceWithItsErrors(t *testing.T) {
	invalid := lessonResponse(validLesson(t) + "\n\n<Quiz>")
	generator, requests := scripted(t, invalid, lessonResponse(validLesson(t)))
	if _, err := generator.GenerateLessonContent(t.Context(), lessonInput(t)); err != nil {
		t.Fatal(err)
	}
	var second struct{ PreviousErrors []string }
	if err := json.Unmarshal((*requests)[1].Input, &second); err != nil {
		t.Fatal(err)
	}
	if len(second.PreviousErrors) != 1 || !strings.HasSuffix(second.PreviousErrors[0], "composant inconnu <Quiz>") || !strings.HasPrefix(second.PreviousErrors[0], "ligne ") {
		t.Fatalf("previous errors = %q", second.PreviousErrors)
	}

	generator, _ = scripted(t, invalid, invalid)
	_, err := generator.GenerateLessonContent(t.Context(), lessonInput(t))
	assertInvalidOutput(t, err, false)
}

func TestInvalidQuizIsReportedWithTheLesson(t *testing.T) {
	invalid := lessonResponse(validLesson(t))
	invalid["quiz"], invalid["estimatedMinutes"] = map[string]any{"questions": []any{}}, 90
	generator, requests := scripted(t, invalid, lessonResponse(validLesson(t)))
	if _, err := generator.GenerateLessonContent(t.Context(), lessonInput(t)); err != nil {
		t.Fatal(err)
	}
	var second struct{ PreviousErrors []string }
	if err := json.Unmarshal((*requests)[1].Input, &second); err != nil || len(second.PreviousErrors) != 2 {
		t.Fatalf("previous errors = %q, %v", second.PreviousErrors, err)
	}
}

func TestProviderFailureIsNotRetriedByTheGenerator(t *testing.T) {
	failure := errors.New("rate limited")
	generator, requests := scripted(t, failure)
	if _, err := generator.GenerateLessonContent(t.Context(), lessonInput(t)); !errors.Is(err, failure) || len(*requests) != 1 {
		t.Fatalf("error = %v after %d calls", err, len(*requests))
	}
}

// The share of valid lessons after normalization is computed from these outcomes.
func TestLessonValidityIsMeasured(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	otel.SetMeterProvider(sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)))
	for _, responses := range [][]any{
		{lessonResponse(validLesson(t))},
		{lessonResponse(validLesson(t) + "\n\nUn ensemble vide {}.")},
		{lessonResponse(validLesson(t) + "\n\n<Quiz>"), lessonResponse(validLesson(t))},
	} {
		generator, _ := scripted(t, responses...)
		if _, err := generator.GenerateLessonContent(t.Context(), lessonInput(t)); err != nil {
			t.Fatal(err)
		}
	}
	var collected metricdata.ResourceMetrics
	if err := reader.Collect(t.Context(), &collected); err != nil {
		t.Fatal(err)
	}
	outcomes, fixes := map[string]int64{}, int64(0)
	for _, scope := range collected.ScopeMetrics {
		for _, metric := range scope.Metrics {
			sum, ok := metric.Data.(metricdata.Sum[int64])
			if !ok {
				continue
			}
			for _, point := range sum.DataPoints {
				switch metric.Name {
				case "courseai.lesson_mdx.validations":
					outcome, _ := point.Attributes.Value("outcome")
					attempt, _ := point.Attributes.Value("courseai.attempt")
					rule, _ := point.Attributes.Value("courseai.mdx.rule")
					outcomes[outcome.AsString()+"/"+attempt.Emit()+"/"+rule.AsString()] += point.Value
				case "courseai.lesson_mdx.normalization.fixes":
					fixes += point.Value
				}
			}
		}
	}
	want := map[string]int64{"valid_raw/1/": 1, "valid_normalized/1/": 1, "invalid/1/unknown_component": 1, "valid_raw/2/": 1}
	for key, count := range want {
		if outcomes[key] != count {
			t.Fatalf("outcomes = %v, want %v", outcomes, want)
		}
	}
	if len(outcomes) != len(want) || fixes != 2 {
		t.Fatalf("outcomes = %v, fixes = %d", outcomes, fixes)
	}
}
