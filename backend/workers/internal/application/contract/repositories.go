package contract

import (
	"context"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/google/uuid"
)

type GenerationAdmissionUsage struct {
	ActiveRequests int64
	DailyRequests  int64
	PendingJobs    int64
}

type OwnershipRepository interface {
	OwnsGenerationRequest(ctx context.Context, id uuid.UUID, ownerID string) (bool, error)
	OwnsGenerationJob(ctx context.Context, id uuid.UUID, ownerID string) (bool, error)
	OwnsCourse(ctx context.Context, id uuid.UUID, ownerID string) (bool, error)
	OwnsModule(ctx context.Context, id uuid.UUID, ownerID string) (bool, error)
	OwnsLesson(ctx context.Context, id uuid.UUID, ownerID string) (bool, error)
}

type GenerationRequestRepository interface {
	ListCompletionCandidates(ctx context.Context, limit int) ([]uuid.UUID, error)
	SaveGenerationRequest(ctx context.Context, request domain.GenerationRequest) (domain.GenerationRequest, error)
	UpdateGenerationRequest(ctx context.Context, request domain.GenerationRequest) (domain.GenerationRequest, error)
	ListGenerationRequests(ctx context.Context, filters GenerationHistoryFilters) (Page[GenerationSummary], error)
	FindGenerationRequestByID(ctx context.Context, id uuid.UUID) (domain.GenerationRequest, error)
	FindGenerationRequestForUpdate(ctx context.Context, id uuid.UUID) (domain.GenerationRequest, error)
	FindGenerationRequestByCourseID(ctx context.Context, courseID uuid.UUID) (domain.GenerationRequest, error)
	FindGenerationStatusByID(ctx context.Context, id uuid.UUID) (GenerationStatus, error)
	GetGenerationAdmissionUsage(ctx context.Context, ownerID string, createdSince time.Time) (GenerationAdmissionUsage, error)
	DeleteGenerationRequest(ctx context.Context, id uuid.UUID) error
}

type ModuleRepository interface {
	SaveModule(ctx context.Context, module domain.Module) (domain.Module, error)
	SaveModules(ctx context.Context, modules []domain.Module) ([]domain.Module, error)
	UpdateModule(ctx context.Context, module domain.Module) (domain.Module, error)
	FindModuleByID(ctx context.Context, id uuid.UUID) (domain.Module, error)
	ListModulesByCourseID(ctx context.Context, courseID uuid.UUID) ([]domain.Module, error)
	DeleteModule(ctx context.Context, id uuid.UUID) error
}

type LessonRepository interface {
	SaveLesson(ctx context.Context, lesson domain.Lesson) (domain.Lesson, error)
	SaveLessons(ctx context.Context, lessons []domain.Lesson) ([]domain.Lesson, error)
	UpdateLesson(ctx context.Context, lesson domain.Lesson) (domain.Lesson, error)
	CompleteLesson(ctx context.Context, lesson domain.Lesson) (domain.Lesson, error)
	ReplaceLessonContent(ctx context.Context, lesson domain.Lesson) (domain.Lesson, error)
	FindLessonByID(ctx context.Context, id uuid.UUID) (domain.Lesson, error)
	ListLessonsByModuleID(ctx context.Context, moduleID uuid.UUID) ([]domain.Lesson, error)
	DeleteLesson(ctx context.Context, id uuid.UUID) error
}

type ExerciseRepository interface {
	SaveExercise(ctx context.Context, exercise domain.Exercise) (domain.Exercise, error)
	SaveExercises(ctx context.Context, exercises []domain.Exercise) ([]domain.Exercise, error)
	ListExercisesByLessonID(ctx context.Context, lessonID uuid.UUID) ([]domain.Exercise, error)
	DeleteExercisesByLessonID(ctx context.Context, lessonID uuid.UUID) error
}

type QuizRepository interface {
	SaveQuiz(ctx context.Context, quiz domain.Quiz) (domain.Quiz, error)
	SaveQuizzes(ctx context.Context, quizzes []domain.Quiz) ([]domain.Quiz, error)
	ListQuizzesByLessonID(ctx context.Context, lessonID uuid.UUID) ([]domain.Quiz, error)
	DeleteQuizzesByLessonID(ctx context.Context, lessonID uuid.UUID) error
}
