package db

import "testing"

func TestQuerySummaryUsesOperationWithoutSQLArguments(t *testing.T) {
	for sql, expected := range map[string]string{
		"-- name: FindCourse :one\nSELECT * WHERE id = 'private'": "FindCourse",
		"SELECT 'private@example.test'":                           "SELECT",
		"-- name: private@example.test :one\nSELECT 1":            "query",
		"commit": "COMMIT",
	} {
		if got := querySummary(sql); got != expected {
			t.Errorf("summary = %q, want %q", got, expected)
		}
	}
}
