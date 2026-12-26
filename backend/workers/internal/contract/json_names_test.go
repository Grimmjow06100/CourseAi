package contract

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

var lowerCamelCase = regexp.MustCompile(`^[a-z][a-z0-9]*([A-Z][a-z0-9]+)*$`)

// Commands, results and stored documents share the lowerCamelCase names of the
// OpenAPI contract. A field without a tag would be written with its Go name,
// which the API does not read.
func TestExchangedTypesUseLowerCamelCaseJSONNames(t *testing.T) {
	seen := map[reflect.Type]bool{}
	for _, value := range []any{
		BriefQuestionnaireInput{}, BriefFinalizeInput{}, BriefOutput{},
		ArchitectureInput{}, ArchitectureOutput{},
		LessonPlanInput{}, LessonPlanOutput{},
		LessonContentInput{}, LessonContentOutput{},
		QuizInput{}, QuizOutput{},
	} {
		checkJSONNames(t, reflect.TypeOf(value), seen)
	}
	if len(seen) < 20 {
		t.Fatalf("only %d exchanged types were visited", len(seen))
	}
}

func checkJSONNames(t *testing.T, valueType reflect.Type, seen map[reflect.Type]bool) {
	t.Helper()
	switch valueType {
	case reflect.TypeFor[time.Time](), reflect.TypeFor[uuid.UUID](), reflect.TypeFor[json.RawMessage]():
		return
	}
	switch valueType.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Map:
		checkJSONNames(t, valueType.Elem(), seen)
	case reflect.Struct:
		if seen[valueType] {
			return
		}
		seen[valueType] = true
		for index := range valueType.NumField() {
			field := valueType.Field(index)
			if !field.IsExported() {
				continue
			}
			name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			if !lowerCamelCase.MatchString(name) {
				t.Errorf("%s.%s has the JSON name %q, want lowerCamelCase", valueType, field.Name, name)
			}
			checkJSONNames(t, field.Type, seen)
		}
	}
}
