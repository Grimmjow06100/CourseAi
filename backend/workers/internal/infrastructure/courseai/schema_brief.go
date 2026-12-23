package courseai

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/courseai/dto"
)

func analysisSchema() map[string]any {
	return strictSchemaFor(reflect.TypeOf(dto.RequirementsAnalysisResponse{}))
}

func analysisSchemaForSession(session requirements.RequirementsSession) map[string]any {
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

var briefPackage = reflect.TypeOf(brief.TargetBrief{}).PkgPath()
var requirementsPackage = reflect.TypeOf(requirements.RequirementsSession{}).PkgPath()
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
	switch valueType.PkgPath() {
	case briefPackage:
		values := brief.EnumValues()[valueType.Name()]
		// A draft brief encodes an unknown value of these vocabularies as "".
		if slices.Contains(brief.DraftSentinelEnums(), valueType.Name()) {
			return append([]string{""}, values...)
		}
		return values
	case requirementsPackage:
		return requirements.EnumValues()[valueType.Name()]
	default:
		return nil
	}
}
