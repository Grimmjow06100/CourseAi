package courseai

import (
	"reflect"
	"slices"
	"strings"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/course"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/courseai/dto"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

// The schemas are derived from the response types, then tightened with the
// bounds that Go types cannot express.

func briefQuestionnaireSchema(policy requirements.QuestionnairePolicy) map[string]any {
	schema := strictSchemaFor(reflect.TypeFor[dto.BriefQuestionnaireResponse]())
	limitSources(schema, brief.BriefFieldSourceExplicit, brief.BriefFieldSourceInferred, brief.BriefFieldSourceDefault)
	questions := property(schema, "questions")
	questions["maxItems"] = policy.MaxQuestions
	question := questions["items"].(map[string]any)
	fields := property(question, "targetFields")
	fields["minItems"], fields["maxItems"] = 1, 1
	property(question, "options")["maxItems"] = policy.MaxOptionsPerQuestion
	return schema
}

func briefFinalizeSchema() map[string]any {
	schema := strictSchemaFor(reflect.TypeFor[dto.BriefFinalizeResponse]())
	limitSources(schema, brief.ModelFieldSources()...)
	schema["properties"].(map[string]any)["decision"] = enumSchema([]string{
		string(requirements.AnalysisDecisionReadyForConfirmation), string(requirements.AnalysisDecisionOutOfScope)})
	return schema
}

func architectureSchema() map[string]any {
	return strictSchemaFor(reflect.TypeFor[dto.ArchitectureResponse]())
}

func lessonPlanSchema() map[string]any {
	return strictSchemaFor(reflect.TypeFor[dto.LessonPlanResponse]())
}

func lessonContentSchema(count course.QuestionRange) map[string]any {
	schema := strictSchemaFor(reflect.TypeFor[dto.LessonContentResponse]())
	limitQuestions(property(schema, "quiz"), count)
	return schema
}

func quizSchema(count course.QuestionRange, lessonRefs []string) map[string]any {
	schema := strictSchemaFor(reflect.TypeFor[dto.QuizResponse]())
	limitQuestions(schema, count)
	question := property(schema, "questions")["items"].(map[string]any)
	question["properties"].(map[string]any)["sourceLesson"] = enumSchema(lessonRefs)
	return schema
}

func property(schema map[string]any, name string) map[string]any {
	return schema["properties"].(map[string]any)[name].(map[string]any)
}

func limitQuestions(schema map[string]any, count course.QuestionRange) {
	questions := property(schema, "questions")
	questions["minItems"], questions["maxItems"] = count.Min, count.Max
}

func limitSources(schema map[string]any, sources ...brief.BriefFieldSource) {
	deduction := property(schema, "deductions")["items"].(map[string]any)
	deduction["properties"].(map[string]any)["source"] = enumSchema(textutil.Strings(sources))
}

func objectSchema(required []string, properties map[string]any) map[string]any {
	return map[string]any{"type": "object", "additionalProperties": false, "required": required, "properties": properties}
}

func enumSchema(values []string) map[string]any {
	return map[string]any{"type": "string", "enum": values}
}

func strictSchemaFor(valueType reflect.Type) map[string]any {
	if values := enumValuesFor(valueType); len(values) > 0 {
		return enumSchema(values)
	}
	switch valueType.Kind() {
	case reflect.Pointer:
		return map[string]any{"anyOf": []any{strictSchemaFor(valueType.Elem()), map[string]any{"type": "null"}}}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int:
		return map[string]any{"type": "integer"}
	case reflect.Slice:
		return map[string]any{"type": "array", "items": strictSchemaFor(valueType.Elem())}
	case reflect.Struct:
		required := make([]string, 0, valueType.NumField())
		properties := make(map[string]any, valueType.NumField())
		for index := range valueType.NumField() {
			field := valueType.Field(index)
			name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			required = append(required, name)
			properties[name] = strictSchemaFor(field.Type)
		}
		return objectSchema(required, properties)
	default:
		return map[string]any{"type": "string"}
	}
}

func enumValuesFor(valueType reflect.Type) []string {
	switch valueType.PkgPath() {
	case reflect.TypeFor[brief.TargetBrief]().PkgPath():
		values := brief.EnumValues()[valueType.Name()]
		// A draft brief encodes an unknown value of these vocabularies as "".
		if slices.Contains(brief.DraftSentinelEnums(), valueType.Name()) {
			return append([]string{""}, values...)
		}
		return values
	case reflect.TypeFor[requirements.Questionnaire]().PkgPath():
		return requirements.EnumValues()[valueType.Name()]
	case reflect.TypeFor[course.Quiz]().PkgPath():
		if valueType == reflect.TypeFor[course.QuizQuestionType]() {
			return textutil.Strings(course.QuizQuestionTypes())
		}
	}
	return nil
}
