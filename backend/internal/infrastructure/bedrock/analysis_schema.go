package bedrock

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"

	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/courseai"
)

const analysisNullInstructions = "For each output schema property described as using an empty string when absent, return an empty string instead of null. Follow this encoding even when the analysis instructions show null for that property."

// The analysis schema exceeds Bedrock's nullable-property limit. Encode
// nullable strings and dates as strings on the wire and restore null below.
// The prompt carries the questionnaire budget, which is enforced after decoding.
func analysisWireSchema(schema map[string]any) map[string]any {
	if element := nullableElement(schema); element != nil {
		wire := analysisWireSchema(element)
		if element["type"] == "string" {
			wire["description"] = "Use an empty string when the value is absent."
			return wire
		}
		return map[string]any{"anyOf": []any{wire, map[string]any{"type": "null"}}}
	}
	wire := maps.Clone(schema)
	if properties, ok := schema["properties"].(map[string]any); ok {
		fields := maps.Clone(properties)
		for name, property := range properties {
			if child, ok := property.(map[string]any); ok {
				fields[name] = analysisWireSchema(child)
			}
		}
		wire["properties"] = fields
	}
	if items, ok := schema["items"].(map[string]any); ok {
		wire["items"] = analysisWireSchema(items)
	}
	delete(wire, "maxItems")
	return wire
}

func restoreAnalysisJSON(schema map[string]any, raw json.RawMessage) (json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, fmt.Errorf("%w: decode Bedrock analysis", courseai.ErrInvalidModelOutput)
	}
	value, err := restoreAnalysisValue(schema, value)
	if err != nil {
		return nil, err
	}
	return json.Marshal(value)
}

func restoreAnalysisValue(schema map[string]any, value any) (any, error) {
	if element := nullableElement(schema); element != nil {
		if text, ok := value.(string); ok && text == "" && element["type"] == "string" {
			return nil, nil
		}
		return restoreAnalysisValue(element, value)
	}
	switch value := value.(type) {
	case map[string]any:
		properties, _ := schema["properties"].(map[string]any)
		for name, property := range properties {
			child, schemaOK := property.(map[string]any)
			field, present := value[name]
			if schemaOK && present {
				normalized, err := restoreAnalysisValue(child, field)
				if err != nil {
					return nil, err
				}
				value[name] = normalized
			}
		}
	case []any:
		if limit, ok := schema["maxItems"].(int); ok && len(value) > limit {
			return nil, fmt.Errorf("%w: Bedrock analysis exceeded an array limit of %d", courseai.ErrInvalidModelOutput, limit)
		}
		if child, ok := schema["items"].(map[string]any); ok {
			for index, item := range value {
				normalized, err := restoreAnalysisValue(child, item)
				if err != nil {
					return nil, err
				}
				value[index] = normalized
			}
		}
	}
	return value, nil
}

// courseai builds its analysis pointers as anyOf [value schema, null].
func nullableElement(schema map[string]any) map[string]any {
	options, ok := schema["anyOf"].([]any)
	if !ok || len(options) != 2 {
		return nil
	}
	null, ok := options[1].(map[string]any)
	if !ok || null["type"] != "null" {
		return nil
	}
	element, _ := options[0].(map[string]any)
	return element
}
