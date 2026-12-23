// Package job names the computations requested by the API.
package job

type Kind string

const (
	KindAnalysis      Kind = "analysis"
	KindArchitecture  Kind = "architecture"
	KindLessonPlan    Kind = "lesson_plan"
	KindLessonContent Kind = "lesson_content"
)
