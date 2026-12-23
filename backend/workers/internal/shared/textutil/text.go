// Package textutil provides context-free text normalization helpers.
package textutil

import (
	"slices"
	"strings"
)

// CollapseWhitespace trims value and replaces whitespace runs with one space.
func CollapseWhitespace(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

// NormalizeNonBlank collapses whitespace and removes blank entries.
// It returns an initialized empty slice for an empty input so domain collections
// remain JSON arrays instead of null values.
func NormalizeNonBlank(values []string) []string {
	normalized := make([]string, 0, len(values))
	for _, value := range values {
		if value = CollapseWhitespace(value); value != "" {
			normalized = append(normalized, value)
		}
	}
	return normalized
}

// Unique collapses whitespace, then removes blank and repeated entries.
func Unique(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range NormalizeNonBlank(values) {
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

// Contains reports whether values holds target, ignoring whitespace differences.
func Contains(values []string, target string) bool {
	target = CollapseWhitespace(target)
	return slices.ContainsFunc(values, func(value string) bool { return CollapseWhitespace(value) == target })
}

// Strings converts string-based values, such as the constants of a vocabulary.
func Strings[T ~string](values []T) []string {
	result := make([]string, len(values))
	for index, value := range values {
		result[index] = string(value)
	}
	return result
}

// TrimmedPointer returns nil for blank text or a pointer to its trimmed value.
func TrimmedPointer(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

// TrimmedPointerFrom normalizes an optional string and preserves nil or blank as nil.
func TrimmedPointerFrom(value *string) *string {
	if value == nil {
		return nil
	}
	return TrimmedPointer(*value)
}
