package courseai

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
