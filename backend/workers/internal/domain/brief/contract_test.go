package brief

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// The API serves the brief to clients through OpenAPI. These tests keep the
// JSON names and closed vocabularies of TargetBrief identical on both sides.
func TestTargetBriefMatchesOpenAPIContract(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "api", "src", "main", "resources", "static", "openapi.json"))
	if err != nil {
		t.Fatalf("read OpenAPI contract: %v", err)
	}
	var document struct {
		Components struct {
			Schemas map[string]map[string]any `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatal(err)
	}
	compareBriefSchema(t, document.Components.Schemas, "TargetBriefResponse", reflect.TypeOf(TargetBrief{}), "brief")
}

func compareBriefSchema(t *testing.T, schemas map[string]map[string]any, name string, valueType reflect.Type, path string) {
	t.Helper()
	schema, ok := schemas[name]
	if !ok {
		t.Errorf("%s: OpenAPI schema %s is missing", path, name)
		return
	}
	properties, _ := schema["properties"].(map[string]any)
	declared := make(map[string]bool, valueType.NumField())
	for index := range valueType.NumField() {
		field := valueType.Field(index)
		jsonName, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if jsonName == "" {
			t.Errorf("%s.%s has no json tag", path, field.Name)
			continue
		}
		declared[jsonName] = true
		property, ok := properties[jsonName].(map[string]any)
		if !ok {
			t.Errorf("%s.%s is absent from OpenAPI %s", path, jsonName, name)
			continue
		}
		fieldType := elementType(field.Type)
		if field.Type.Kind() == reflect.Slice || (field.Type.Kind() == reflect.Pointer && field.Type.Elem().Kind() == reflect.Slice) {
			if items, ok := property["items"].(map[string]any); ok {
				property = items
			}
		}
		if fieldType.Kind() == reflect.Struct && fieldType != reflect.TypeOf(time.Time{}) {
			reference := schemaReference(property)
			if reference == "" {
				t.Errorf("%s.%s does not reference an OpenAPI object", path, jsonName)
				continue
			}
			compareBriefSchema(t, schemas, reference, fieldType, path+"."+jsonName)
			continue
		}
		compareEnum(t, path+"."+jsonName, fieldType, property)
	}
	for jsonName := range properties {
		if !declared[jsonName] {
			t.Errorf("%s.%s exists in OpenAPI %s but not in Go", path, jsonName, name)
		}
	}
}

func compareEnum(t *testing.T, path string, fieldType reflect.Type, property map[string]any) {
	t.Helper()
	if fieldType.PkgPath() != reflect.TypeOf(Level("")).PkgPath() || fieldType.Name() == "BriefFieldPath" {
		return
	}
	expected := EnumValues()[fieldType.Name()]
	if expected == nil {
		return
	}
	if slices.Contains(DraftSentinelEnums(), fieldType.Name()) {
		expected = append([]string{""}, expected...)
	}
	var actual []string
	values, _ := property["enum"].([]any)
	for _, value := range values {
		text, _ := value.(string)
		actual = append(actual, text)
	}
	slices.Sort(expected)
	slices.Sort(actual)
	if !slices.Equal(expected, actual) {
		t.Errorf("%s enum = %v in OpenAPI, want %v from the domain", path, actual, expected)
	}
}

func elementType(valueType reflect.Type) reflect.Type {
	for valueType.Kind() == reflect.Pointer || valueType.Kind() == reflect.Slice {
		valueType = valueType.Elem()
	}
	return valueType
}

func schemaReference(property map[string]any) string {
	reference, _ := property["$ref"].(string)
	if all, ok := property["allOf"].([]any); ok && len(all) > 0 {
		if first, ok := all[0].(map[string]any); ok {
			reference, _ = first["$ref"].(string)
		}
	}
	return reference[strings.LastIndex(reference, "/")+1:]
}

func TestTargetBriefFieldPathsResolveToJSONFields(t *testing.T) {
	for _, path := range TargetBriefFieldPaths() {
		valueType := reflect.TypeOf(TargetBrief{})
		for segment := range strings.SplitSeq(string(path), ".") {
			valueType = elementType(valueType)
			field, ok := jsonField(valueType, segment)
			if !ok {
				t.Errorf("field path %s does not resolve at %s", path, segment)
				break
			}
			valueType = field.Type
		}
	}
	for _, serverOwned := range []BriefFieldPath{"version", "confirmedAt", "resolution", "resolution.evidence"} {
		if serverOwned.Validate() == nil {
			t.Errorf("server-owned path %s must not be targetable", serverOwned)
		}
	}
}

func jsonField(valueType reflect.Type, name string) (reflect.StructField, bool) {
	for index := range valueType.NumField() {
		field := valueType.Field(index)
		if jsonName, _, _ := strings.Cut(field.Tag.Get("json"), ","); jsonName == name {
			return field, true
		}
	}
	return reflect.StructField{}, false
}

func TestTargetBriefEncodesCamelCaseAndDecodesLegacyPascalCase(t *testing.T) {
	encoded, err := json.Marshal(TargetBrief{CurrentLevel: LevelBeginner, Resolution: BriefResolution{ConfirmedByUser: true}})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"currentLevel"`, `"scope":{"includedTopics"`, `"resolution":{"confirmedByUser"`} {
		if !strings.Contains(string(encoded), key) {
			t.Fatalf("encoded brief lacks %s: %s", key, encoded)
		}
	}
	var legacy TargetBrief
	if err := json.Unmarshal([]byte(`{"Title":"Go","CurrentLevel":"beginner","Scope":{"Depth":"practical"}}`), &legacy); err != nil {
		t.Fatal(err)
	}
	if legacy.Title != "Go" || legacy.CurrentLevel != LevelBeginner || legacy.Scope.Depth != ScopeDepthPractical {
		t.Fatalf("legacy PascalCase brief was not decoded: %+v", legacy)
	}
}
