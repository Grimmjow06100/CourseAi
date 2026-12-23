package courseai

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
