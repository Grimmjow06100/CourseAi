package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestLessonCompletionRequiresGeneratedContent(t *testing.T) {
	t.Parallel()

	lesson, err := NewLessonAt(NewLessonParams{
		ModuleID:                 uuid.New(),
		Order:                    1,
		Title:                    "Introduction",
		Type:                     LessonTypeTheory,
		EstimatedDurationMinutes: 15,
		LearningGoal:             "Comprendre les bases",
	}, time.Unix(0, 0))
	if err != nil {
		t.Fatalf("NewLessonAt() error = %v", err)
	}

	if err := lesson.MarkCompletedAt(time.Unix(1, 0)); !errors.Is(err, ErrLessonContentRequired) {
		t.Fatalf("MarkCompletedAt() error = %v, want ErrLessonContentRequired", err)
	}
	if lesson.IsCompleted() {
		t.Fatal("lesson without generated content must not be completed")
	}

	completedAt := time.Unix(1, 0)
	lesson.CompletedAt = &completedAt
	if err := lesson.Validate(); !errors.Is(err, ErrLessonContentRequired) {
		t.Fatalf("Validate() error = %v, want ErrLessonContentRequired", err)
	}
}

func TestLessonContentMutationResetsCompletion(t *testing.T) {
	t.Parallel()

	lesson, err := NewLessonAt(NewLessonParams{
		ModuleID:                 uuid.New(),
		Order:                    1,
		Title:                    "Commandes",
		Type:                     LessonTypePractice,
		EstimatedDurationMinutes: 20,
		LearningGoal:             "Executer des commandes",
	}, time.Unix(0, 0))
	if err != nil {
		t.Fatalf("NewLessonAt() error = %v", err)
	}
	if err := lesson.AttachContent("# Commandes"); err != nil {
		t.Fatalf("AttachContent() error = %v", err)
	}
	completedAt := time.Unix(1, 0)
	if err := lesson.MarkCompletedAt(completedAt); err != nil {
		t.Fatalf("MarkCompletedAt() error = %v", err)
	}
	if !lesson.IsCompleted() {
		t.Fatal("lesson with generated content should be completed")
	}

	if err := lesson.AttachContent("# Commandes mises a jour"); err != nil {
		t.Fatalf("AttachContent() update error = %v", err)
	}
	if lesson.IsCompleted() || lesson.CompletedAt != nil {
		t.Fatal("content regeneration must reset completion")
	}

	if err := lesson.MarkCompletedAt(completedAt); err != nil {
		t.Fatalf("MarkCompletedAt() after regeneration error = %v", err)
	}
	exercise, err := NewExerciseAt(NewExerciseParams{
		LessonID:             lesson.ID,
		Type:                 ExerciseTypeCommandLine,
		Difficulty:           DifficultyBeginner,
		Title:                "Lister les fichiers",
		Objective:            "Utiliser ls",
		InstructionsMarkdown: "Executez la commande ls.",
		ContentMarkdown:      "`ls -la`",
		CorrectionMarkdown:   "La commande affiche les fichiers.",
	}, completedAt)
	if err != nil {
		t.Fatalf("NewExerciseAt() error = %v", err)
	}
	if err := lesson.AddExercise(exercise); err != nil {
		t.Fatalf("AddExercise() error = %v", err)
	}
	if lesson.IsCompleted() || lesson.CompletedAt != nil {
		t.Fatal("adding generated activity must reset completion")
	}
}

func TestModuleCompletionRequiresEveryLesson(t *testing.T) {
	t.Parallel()

	now := time.Unix(0, 0)
	module, err := NewModuleAt(NewModuleParams{
		CourseID:    uuid.New(),
		Order:       1,
		Title:       "Fondations",
		Description: "Les bases",
	}, now)
	if err != nil {
		t.Fatalf("NewModuleAt() error = %v", err)
	}
	first := newCompletedLessonForTest(t, module.ID, 1, now)
	second := newLessonWithContentForTest(t, module.ID, 2, now)
	if err := module.AddLesson(first); err != nil {
		t.Fatalf("AddLesson(first) error = %v", err)
	}
	if err := module.AddLesson(second); err != nil {
		t.Fatalf("AddLesson(second) error = %v", err)
	}
	if module.IsCompleted() {
		t.Fatal("module must remain incomplete while one lesson is incomplete")
	}

	if err := module.Lessons[1].MarkCompletedAt(now); err != nil {
		t.Fatalf("MarkCompletedAt(second) error = %v", err)
	}
	if !module.IsCompleted() {
		t.Fatal("module should be completed when every lesson is completed")
	}

	empty := module
	empty.Lessons = nil
	if empty.IsCompleted() {
		t.Fatal("empty module must not be completed")
	}
}

func TestCourseCompletionRequiresEveryModule(t *testing.T) {
	t.Parallel()

	now := time.Unix(0, 0)
	course, err := NewCourseAt(NewCourseParams{
		RequestID:         uuid.New(),
		ClerkUserID:       "user_completion_test",
		Language:          CourseLanguageEN,
		InitialUserPrompt: "Learn Go",
		Title:             "Go",
		Synopsis:          "Learn Go",
		CurrentLevel:      LevelBeginner,
		TargetLevel:       LevelAdvanced,
	}, now)
	if err != nil {
		t.Fatalf("NewCourseAt() error = %v", err)
	}
	first := newCompletedModuleForTest(t, course.ID, 1, now)
	second, err := NewModuleAt(NewModuleParams{
		CourseID:    course.ID,
		Order:       2,
		Title:       "Applications",
		Description: "Construire une application",
	}, now)
	if err != nil {
		t.Fatalf("NewModuleAt(second) error = %v", err)
	}
	secondLesson := newLessonWithContentForTest(t, second.ID, 1, now)
	if err := second.AddLesson(secondLesson); err != nil {
		t.Fatalf("AddLesson(second) error = %v", err)
	}
	if err := course.AddModule(first); err != nil {
		t.Fatalf("AddModule(first) error = %v", err)
	}
	if err := course.AddModule(second); err != nil {
		t.Fatalf("AddModule(second) error = %v", err)
	}
	if course.IsCompleted() {
		t.Fatal("course must remain incomplete while one module is incomplete")
	}

	if err := course.Modules[1].Lessons[0].MarkCompletedAt(now); err != nil {
		t.Fatalf("MarkCompletedAt(second module lesson) error = %v", err)
	}
	if !course.IsCompleted() {
		t.Fatal("course should be completed when every module is completed")
	}

	empty := course
	empty.Modules = nil
	if empty.IsCompleted() {
		t.Fatal("course without modules must not be completed")
	}
}

func TestCourseProgressCountsEveryLesson(t *testing.T) {
	t.Parallel()

	now := time.Unix(0, 0)
	course := newValidCourseForTest(t, now)
	module, err := NewModuleAt(NewModuleParams{
		CourseID:    course.ID,
		Order:       1,
		Title:       "Progression",
		Description: "Mesurer la progression",
	}, now)
	if err != nil {
		t.Fatalf("NewModuleAt() error = %v", err)
	}
	lessons := []Lesson{
		newCompletedLessonForTest(t, module.ID, 1, now),
		newCompletedLessonForTest(t, module.ID, 2, now),
	}
	for _, lesson := range lessons {
		if err := module.AddLesson(lesson); err != nil {
			t.Fatalf("AddLesson() error = %v", err)
		}
	}
	withoutContent, err := NewLessonAt(NewLessonParams{
		ModuleID:                 module.ID,
		Order:                    3,
		Title:                    "Contenu a venir",
		Type:                     LessonTypeTheory,
		EstimatedDurationMinutes: 10,
		LearningGoal:             "Attendre la generation",
	}, now)
	if err != nil {
		t.Fatalf("NewLessonAt() error = %v", err)
	}
	if err := module.AddLesson(withoutContent); err != nil {
		t.Fatalf("AddLesson(withoutContent) error = %v", err)
	}
	if err := course.AddModule(module); err != nil {
		t.Fatalf("AddModule() error = %v", err)
	}

	if got := course.ProgressPercent(); got != 66 {
		t.Fatalf("ProgressPercent() = %d, want 66", got)
	}
	if course.IsCompleted() {
		t.Fatal("course with an ungenerated lesson must not be completed")
	}

	if err := course.Modules[0].Lessons[2].AttachContent("# Contenu"); err != nil {
		t.Fatalf("AttachContent() error = %v", err)
	}
	if err := course.Modules[0].Lessons[2].MarkCompletedAt(now); err != nil {
		t.Fatalf("MarkCompletedAt() error = %v", err)
	}
	if got := course.ProgressPercent(); got != 100 {
		t.Fatalf("ProgressPercent() after completion = %d, want 100", got)
	}
}

func newLessonWithContentForTest(t *testing.T, moduleID uuid.UUID, order int, now time.Time) Lesson {
	t.Helper()
	lesson, err := NewLessonAt(NewLessonParams{
		ModuleID:                 moduleID,
		Order:                    order,
		Title:                    "Lesson",
		Type:                     LessonTypeTheory,
		EstimatedDurationMinutes: 15,
		LearningGoal:             "Learn",
	}, now)
	if err != nil {
		t.Fatalf("NewLessonAt() error = %v", err)
	}
	if err := lesson.AttachContent("# Lesson"); err != nil {
		t.Fatalf("AttachContent() error = %v", err)
	}
	return lesson
}

func newCompletedLessonForTest(t *testing.T, moduleID uuid.UUID, order int, now time.Time) Lesson {
	t.Helper()
	lesson := newLessonWithContentForTest(t, moduleID, order, now)
	if err := lesson.MarkCompletedAt(now); err != nil {
		t.Fatalf("MarkCompletedAt() error = %v", err)
	}
	return lesson
}

func newCompletedModuleForTest(t *testing.T, courseID uuid.UUID, order int, now time.Time) Module {
	t.Helper()
	module, err := NewModuleAt(NewModuleParams{
		CourseID:    courseID,
		Order:       order,
		Title:       "Module",
		Description: "Description",
	}, now)
	if err != nil {
		t.Fatalf("NewModuleAt() error = %v", err)
	}
	if err := module.AddLesson(newCompletedLessonForTest(t, module.ID, 1, now)); err != nil {
		t.Fatalf("AddLesson() error = %v", err)
	}
	return module
}
