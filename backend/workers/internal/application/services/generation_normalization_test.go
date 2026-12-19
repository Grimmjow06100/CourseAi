package services

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/google/uuid"
)

type normalizationClock struct{ now time.Time }

func (c normalizationClock) Now() time.Time { return c.now }

func TestNormalizeGeneratedCourseAllowsGeneratedModulesWithoutIDs(t *testing.T) {
	clock := normalizationClock{now: time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)}
	request, err := domain.NewGenerationRequestAt("je veux une formation sur linux", "user_test", clock.Now())
	if err != nil {
		t.Fatalf("create request: %v", err)
	}

	service := NewCourseGeneratorService(nil, nil, clock, CourseGeneratorConfig{})
	generatedCourse := domain.Course{
		Language:          domain.CourseLanguageFR,
		InitialUserPrompt: request.InitialUserPrompt,
		Title:             "Formation Linux",
		Synopsis:          "Apprendre Linux de maniere progressive.",
		CurrentLevel:      domain.LevelBeginner,
		TargetLevel:       domain.LevelIntermediate,
		Goals:             []string{"Maitriser la ligne de commande"},
		AcquiredSkills:    []string{"Utiliser les commandes Linux essentielles"},
		Modules: []domain.Module{
			{
				Order:             1,
				Title:             "Fondamentaux Linux",
				Description:       "Comprendre le systeme, le shell et les commandes essentielles.",
				KeyLearningPoints: []string{"Shell", "Systeme de fichiers", "Commandes essentielles"},
			},
		},
	}

	course, err := service.normalizeGeneratedCourse(request, generatedCourse)
	if err != nil {
		t.Fatalf("expected generated course with raw modules to be accepted: %v", err)
	}
	if len(course.Modules) != 1 {
		t.Fatalf("expected generated module to be preserved, got %d", len(course.Modules))
	}
	if course.Modules[0].ID != uuid.Nil {
		t.Fatalf("expected raw generated module id to stay empty before module normalization")
	}

	modules, err := service.normalizeGeneratedModules(course.ID, course.Modules)
	if err != nil {
		t.Fatalf("expected modules to be normalized with backend ids: %v", err)
	}
	if len(modules) != 1 {
		t.Fatalf("expected one normalized module, got %d", len(modules))
	}
	if modules[0].ID == uuid.Nil {
		t.Fatal("expected normalized module id to be generated")
	}
	if modules[0].CourseID != course.ID {
		t.Fatalf("expected module course id %s, got %s", course.ID, modules[0].CourseID)
	}

	course.Modules = modules
	if err := course.ValidateWithRelations(); err != nil {
		t.Fatalf("expected course with normalized modules to pass relation validation: %v", err)
	}
}

func TestAttachGeneratedContentPreservesRawOutput(t *testing.T) {
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	lesson, err := domain.NewLessonAt(domain.NewLessonParams{
		ModuleID:                 uuid.New(),
		Order:                    1,
		Title:                    "Commandes Linux essentielles",
		Type:                     domain.LessonTypeMixed,
		EstimatedDurationMinutes: 45,
		LearningGoal:             "Utiliser les commandes de base du shell.",
		RequiresDiagram:          false,
		TechnicalKeywords:        []string{"shell", "linux"},
	}, now)
	if err != nil {
		t.Fatalf("create lesson: %v", err)
	}

	exercise, err := domain.NewExerciseAt(domain.NewExerciseParams{
		LessonID:             lesson.ID,
		Type:                 domain.ExerciseTypeGuidedLab,
		Difficulty:           domain.DifficultyBeginner,
		Title:                "Explorer le systeme de fichiers",
		Objective:            "Naviguer entre les dossiers.",
		InstructionsMarkdown: "Utilise `pwd`, `ls` et `cd`.",
		ContentMarkdown:      "Liste le contenu de ton repertoire courant.",
		CorrectionMarkdown:   "`pwd` affiche le chemin courant et `ls` liste les fichiers.",
		Payload:              domain.ExercisePayload{"commands": []string{"pwd", "ls", "cd"}},
	}, now)
	if err != nil {
		t.Fatalf("create exercise: %v", err)
	}

	answer := "ls"
	quiz, err := domain.NewQuizAt(domain.NewQuizParams{
		LessonID:   lesson.ID,
		Type:       domain.QuizTypeSingleChoice,
		Difficulty: domain.DifficultyBeginner,
		Title:      "Quiz shell",
		Objective:  "Verifier les commandes de base.",
		Questions: []domain.QuizQuestion{
			{
				Order:    1,
				Type:     domain.QuizQuestionTypeSingleChoice,
				Question: "Quelle commande liste les fichiers ?",
				Options: []domain.QuizOption{
					{Order: 1, Text: "cd"},
					{Order: 2, Text: "ls"},
				},
				Answer:     domain.QuizAnswer{Answer: &answer},
				Correction: "`ls` liste les fichiers du dossier courant.",
			},
		},
	}, now)
	if err != nil {
		t.Fatalf("create quiz: %v", err)
	}

	raw := json.RawMessage(`{"contentMarkdown":"# Linux","exercises":[{"title":"Explorer"}],"quizzes":[{"title":"Quiz shell"}]}`)
	service := NewCourseGeneratorService(nil, nil, normalizationClock{now: now}, CourseGeneratorConfig{})

	lessonWithContent, err := service.attachGeneratedContent(lesson, contract.LessonContentOutput{
		ContentMarkdown: "# Linux",
		Exercises:       []domain.Exercise{exercise},
		Quizzes:         []domain.Quiz{quiz},
		Raw:             raw,
	})
	if err != nil {
		t.Fatalf("attach generated content: %v", err)
	}

	if string(lessonWithContent.RawContentOutput) != string(raw) {
		t.Fatalf("unexpected lesson raw output: %s", string(lessonWithContent.RawContentOutput))
	}
	if len(lessonWithContent.Exercises) != 1 || string(lessonWithContent.Exercises[0].RawAIOutput) != string(raw) {
		t.Fatalf("unexpected exercise raw output: %#v", lessonWithContent.Exercises)
	}
	if len(lessonWithContent.Quizzes) != 1 || string(lessonWithContent.Quizzes[0].RawAIOutput) != string(raw) {
		t.Fatalf("unexpected quiz raw output: %#v", lessonWithContent.Quizzes)
	}
}

func TestAttachGeneratedContentRejectsActivityPolicyMismatch(t *testing.T) {
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	lesson, err := domain.NewLessonAt(domain.NewLessonParams{
		ModuleID:                 uuid.New(),
		Order:                    1,
		Title:                    "Pratique Linux",
		Type:                     domain.LessonTypePractice,
		EstimatedDurationMinutes: 45,
		LearningGoal:             "Pratiquer les commandes de base du shell.",
		RequiresDiagram:          false,
		TechnicalKeywords:        []string{"shell", "linux"},
	}, now)
	if err != nil {
		t.Fatalf("create lesson: %v", err)
	}

	service := NewCourseGeneratorService(nil, nil, normalizationClock{now: now}, CourseGeneratorConfig{})
	_, err = service.attachGeneratedContent(lesson, contract.LessonContentOutput{
		ContentMarkdown: "# Linux",
		Exercises:       nil,
		Quizzes:         nil,
	})
	if !errors.Is(err, domain.ErrInvalidCollection) {
		t.Fatalf("expected activity policy error, got: %v", err)
	}
}
