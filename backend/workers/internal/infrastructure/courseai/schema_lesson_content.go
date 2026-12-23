package courseai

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

func difficultySchema() map[string]any {
	return enumSchema([]string{"beginner", "intermediate", "advanced"})
}
