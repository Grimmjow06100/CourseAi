package openai

import (
	"encoding/json"
	"reflect"
	"strings"
	"time"

	"github.com/Grimmjow06100/course-ai/backend-go/internal/domain"
	openaidto "github.com/Grimmjow06100/course-ai/backend-go/internal/infrastructure/openai/dto"
)

func analysisSchema() map[string]any {
	return strictSchemaFor(reflect.TypeOf(openaidto.RequirementsAnalysisResponse{}))
}

func analysisSchemaForSession(session domain.RequirementsSession) map[string]any {
	schema := analysisSchema()
	properties := schema["properties"].(map[string]any)
	questionnaire := properties["questionnaire"].(map[string]any)["anyOf"].([]any)[0].(map[string]any)
	questions := questionnaire["properties"].(map[string]any)["questions"].(map[string]any)
	if budget := session.RemainingQuestionnaireBudget(); budget != nil {
		questions["maxItems"] = budget.QuestionsPerRound
	}
	fields := questions["items"].(map[string]any)["properties"].(map[string]any)["targetFields"].(map[string]any)
	fields["minItems"], fields["maxItems"] = 1, 1
	return schema
}

var timeType = reflect.TypeOf(time.Time{})
var rawMessageType = reflect.TypeOf(json.RawMessage{})

func strictSchemaFor(valueType reflect.Type) map[string]any {
	if valueType == timeType {
		return stringSchema()
	}
	if valueType == rawMessageType {
		// Field proposals are explanatory. The authoritative typed value lives in
		// update.draftBrief, so an encoded JSON scalar is sufficient here.
		return stringSchema()
	}
	if valueType.Kind() == reflect.Pointer {
		return map[string]any{"anyOf": []any{strictSchemaFor(valueType.Elem()), map[string]any{"type": "null"}}}
	}
	if values := enumValuesFor(valueType); len(values) > 0 {
		return enumSchema(values)
	}
	switch valueType.Kind() {
	case reflect.String:
		return stringSchema()
	case reflect.Bool:
		return boolSchema()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return integerSchema()
	case reflect.Slice, reflect.Array:
		return arraySchema(strictSchemaFor(valueType.Elem()))
	case reflect.Struct:
		required := make([]string, 0, valueType.NumField())
		properties := make(map[string]any, valueType.NumField())
		for index := 0; index < valueType.NumField(); index++ {
			field := valueType.Field(index)
			if !field.IsExported() {
				continue
			}
			name := field.Tag.Get("json")
			if comma := strings.IndexByte(name, ','); comma >= 0 {
				name = name[:comma]
			}
			if name == "-" {
				continue
			}
			if name == "" {
				name = lowerFirst(field.Name)
			}
			required = append(required, name)
			properties[name] = strictSchemaFor(field.Type)
		}
		return objectSchema(required, properties)
	default:
		return stringSchema()
	}
}

func lowerFirst(value string) string {
	if value == "" || value[0] < 'A' || value[0] > 'Z' {
		return value
	}
	return string(value[0]-'A'+'a') + value[1:]
}

func enumValuesFor(valueType reflect.Type) []string {
	switch valueType.Name() {
	case "AnalysisDecision":
		return []string{"ask_questions", "ready_for_confirmation", "out_of_scope"}
	case "BriefFieldSource":
		return []string{"explicit", "clarification", "inferred", "default"}
	case "BriefConfidence":
		return []string{"low", "medium", "high"}
	case "BriefFieldAssessmentStatus":
		return []string{"known", "missing", "ambiguous", "conflicting"}
	case "Level":
		return []string{"", "beginner", "intermediate", "advanced", "expert", "unknown"}
	case "CourseLanguage":
		return []string{"", "fr", "en"}
	case "ScopeDepth":
		return []string{"", "overview", "practical", "professional", "advanced"}
	case "ScheduleMode":
		return []string{"", "flexible", "deadline"}
	case "LearningPace":
		return []string{"", "relaxed", "standard", "intensive"}
	case "LearningFormat":
		return []string{"", "balanced", "theory", "practice", "project", "assessment"}
	case "LearningMode":
		return []string{"explanation", "guided_practice", "hands_on", "troubleshooting", "quiz", "project"}
	case "FeedbackMode":
		return []string{"", "immediate", "on_demand", "final"}
	case "AssessmentMethod":
		return []string{"quiz", "exercise", "project", "self_check", "interview"}
	case "QuestionnaireQuestionType":
		return []string{"single_choice", "multi_choice", "free_text", "duration", "number", "boolean"}
	case "BriefFieldPath":
		return targetBriefFieldPaths()
	default:
		return nil
	}
}

func targetBriefFieldPaths() []string {
	return []string{
		"title", "synopsis", "subject", "currentLevel", "targetLevel", "goals", "primaryGoal", "secondaryGoals",
		"language", "targetAudience", "targetRole", "professionalContext", "useCase", "priorExperience", "prerequisites",
		"scope.includedTopics", "scope.excludedTopics", "scope.requiredTechnologies", "scope.forbiddenTechnologies", "scope.depth",
		"schedule.mode", "schedule.weeklyAvailabilityMinutes", "schedule.sessionDurationMinutes", "schedule.deadline", "schedule.pace",
		"pedagogy.format", "pedagogy.theoryPracticeRatio", "pedagogy.learningModes", "pedagogy.projectBased",
		"pedagogy.includeQuizzes", "pedagogy.includeExercises", "pedagogy.includeCodeLabs", "pedagogy.feedbackMode",
		"environment", "environment.operatingSystem", "environment.architecture", "environment.runtimeVersions", "environment.tools",
		"environment.cloudProvider", "environment.database", "environment.executionMode", "assessment.methods",
		"assessment.successCriteria", "assessment.passingCriteria", "assessment.finalAssessmentRequired", "assessment.certification",
		"finalProject", "constraints.allowedTools", "constraints.forbiddenTools", "constraints.accessibilityNeeds",
		"constraints.securityConstraints", "constraints.productionContext", "constraints.privacyConstraints", "constraints.other",
		"freshness.requiresCurrentInformation", "freshness.referenceDate", "freshness.officialSourcesOnly", "freshness.targetRelease",
	}
}

func architectureSchema() map[string]any {
	moduleSchema := objectSchema(
		[]string{"order", "title", "description", "keyLearningPoints"},
		map[string]any{
			"order":             integerSchema(),
			"title":             stringSchema(),
			"description":       stringSchema(),
			"keyLearningPoints": arraySchema(stringSchema()),
		},
	)

	finalProjectSchema := objectSchema(
		[]string{"title", "description", "constraints"},
		map[string]any{
			"title":       stringSchema(),
			"description": stringSchema(),
			"constraints": arraySchema(stringSchema()),
		},
	)

	return objectSchema(
		[]string{"title", "synopsis", "targetAudience", "prerequisites", "goals", "acquiredSkills", "modules", "finalProject"},
		map[string]any{
			"title":          stringSchema(),
			"synopsis":       stringSchema(),
			"targetAudience": stringSchema(),
			"prerequisites":  arraySchema(stringSchema()),
			"goals":          arraySchema(stringSchema()),
			"acquiredSkills": arraySchema(stringSchema()),
			"modules":        arraySchema(moduleSchema),
			"finalProject":   finalProjectSchema,
		},
	)
}

func lessonsSchema() map[string]any {
	lessonSchema := objectSchema(
		[]string{"order", "title", "type", "estimatedDuration", "learningGoal", "requiresDiagram", "technicalKeywords"},
		map[string]any{
			"order":             integerSchema(),
			"title":             stringSchema(),
			"type":              enumSchema([]string{"theory", "practice", "mixed", "quiz"}),
			"estimatedDuration": integerSchema(),
			"learningGoal":      stringSchema(),
			"requiresDiagram":   boolSchema(),
			"technicalKeywords": arraySchema(stringSchema()),
		},
	)

	return objectSchema(
		[]string{"moduleOrder", "moduleTitle", "lessons"},
		map[string]any{
			"moduleOrder": integerSchema(),
			"moduleTitle": stringSchema(),
			"lessons":     arraySchema(lessonSchema),
		},
	)
}

func lessonContentSchema() map[string]any {
	return objectSchema(
		[]string{"contentMarkdown", "exercises", "quizzes"},
		map[string]any{
			"contentMarkdown": stringSchema(),
			"exercises":       arraySchema(lessonExerciseSchema()),
			"quizzes":         arraySchema(lessonQuizSchema()),
		},
	)
}

func lessonExerciseSchema() map[string]any {
	return objectSchema(
		[]string{
			"type",
			"difficulty",
			"title",
			"objective",
			"instructionsMarkdown",
			"contentMarkdown",
			"correctionMarkdown",
			"payload",
		},
		map[string]any{
			"type":                 enumSchema([]string{"guided_lab", "coding", "debugging", "configuration", "scenario", "written_answer", "command_line", "mixed"}),
			"difficulty":           difficultySchema(),
			"title":                stringSchema(),
			"objective":            stringSchema(),
			"instructionsMarkdown": stringSchema(),
			"contentMarkdown":      stringSchema(),
			"correctionMarkdown":   stringSchema(),
			"payload":              lessonExercisePayloadSchema(),
		},
	)
}

func lessonExercisePayloadSchema() map[string]any {
	return objectSchema(
		[]string{"tasks", "resources", "starterCode", "expectedOutput", "hints"},
		map[string]any{
			"tasks":          arraySchema(stringSchema()),
			"resources":      arraySchema(stringSchema()),
			"starterCode":    nullableStringSchema(),
			"expectedOutput": nullableStringSchema(),
			"hints":          arraySchema(stringSchema()),
		},
	)
}

func lessonQuizSchema() map[string]any {
	return objectSchema(
		[]string{"type", "difficulty", "title", "objective", "questions"},
		map[string]any{
			"type":       enumSchema([]string{"single_choice", "multiple_choice", "true_false", "short_answer", "mixed"}),
			"difficulty": difficultySchema(),
			"title":      stringSchema(),
			"objective":  stringSchema(),
			"questions":  arraySchema(lessonQuizQuestionSchema()),
		},
	)
}

func lessonQuizQuestionSchema() map[string]any {
	return objectSchema(
		[]string{"order", "type", "question", "options", "answer", "correction"},
		map[string]any{
			"order":      integerSchema(),
			"type":       enumSchema([]string{"single_choice", "multiple_choice", "true_false", "short_answer"}),
			"question":   stringSchema(),
			"options":    arraySchema(lessonQuizOptionSchema()),
			"answer":     lessonQuizAnswerSchema(),
			"correction": stringSchema(),
		},
	)
}

func lessonQuizOptionSchema() map[string]any {
	return objectSchema(
		[]string{"order", "text"},
		map[string]any{
			"order": integerSchema(),
			"text":  stringSchema(),
		},
	)
}

func lessonQuizAnswerSchema() map[string]any {
	return objectSchema(
		[]string{"answer", "answers"},
		map[string]any{
			"answer":  nullableStringSchema(),
			"answers": arraySchema(stringSchema()),
		},
	)
}

func objectSchema(required []string, properties map[string]any) map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             required,
		"properties":           properties,
	}
}

func arraySchema(items map[string]any) map[string]any {
	return map[string]any{
		"type":  "array",
		"items": items,
	}
}

func stringSchema() map[string]any {
	return map[string]any{"type": "string"}
}

func nullableStringSchema() map[string]any {
	return map[string]any{"type": []string{"string", "null"}}
}

func boolSchema() map[string]any {
	return map[string]any{"type": "boolean"}
}

func integerSchema() map[string]any {
	return map[string]any{"type": "integer"}
}

func difficultySchema() map[string]any {
	return enumSchema([]string{"beginner", "intermediate", "advanced"})
}

func enumSchema(values []string) map[string]any {
	return map[string]any{
		"type": "string",
		"enum": values,
	}
}
