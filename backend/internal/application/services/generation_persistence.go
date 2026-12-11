package services

import (
	"context"
	"encoding/json"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/jsonutil"
	"github.com/google/uuid"
)

func (s *CourseGeneratorService) updateRequestStep(ctx context.Context, requestID uuid.UUID, step string) (domain.GenerationRequest, error) {
	var updatedRequest domain.GenerationRequest
	err := s.withinTx(ctx, func(ctx context.Context, repositories contract.TransactionalRepositories) error {
		request, err := repositories.GenerationRequests().FindGenerationRequestForUpdate(ctx, requestID)
		if err != nil {
			return err
		}

		now := s.now()
		if request.PipelineStatus == domain.PipelineStatusQueued {
			if err := request.MarkRunning(step, now); err != nil {
				return err
			}
		} else if request.PipelineStatus.IsTerminal() || request.PipelineStatus == domain.PipelineStatusAwaitingClarification {
			// A newer checkpoint or a user action owns the next transition.
			return errGenerationSuperseded
		} else if err := request.UpdateStep(step, now); err != nil {
			return err
		}

		updatedRequest, err = repositories.GenerationRequests().UpdateGenerationRequest(ctx, request)
		return err
	})
	return updatedRequest, err
}

func (s *CourseGeneratorService) persistArchitecture(ctx context.Context, request domain.GenerationRequest, generatedCourse domain.Course, rawOutput json.RawMessage) (domain.Course, error) {
	course, err := s.normalizeGeneratedCourse(request, generatedCourse)
	if err != nil {
		return domain.Course{}, err
	}
	course.RawArchitectureOutput = jsonutil.Clone(rawOutput)

	modules, err := s.normalizeGeneratedModules(course.ID, course.Modules)
	if err != nil {
		return domain.Course{}, err
	}
	course.Modules = modules

	var savedCourse domain.Course
	err = s.withinTx(ctx, func(ctx context.Context, repositories contract.TransactionalRepositories) error {
		persistedCourse, err := repositories.Courses().SaveCourse(ctx, course)
		if err != nil {
			return err
		}

		savedModules, err := repositories.Modules().SaveModules(ctx, modules)
		if err != nil {
			return err
		}

		persistedCourse.Modules = savedModules
		savedCourse = persistedCourse
		return nil
	})
	return savedCourse, err
}

func (s *CourseGeneratorService) persistLessonPlan(ctx context.Context, module domain.Module, lessons []domain.Lesson) ([]domain.Lesson, error) {
	var savedLessons []domain.Lesson
	err := s.withinTx(ctx, func(ctx context.Context, repositories contract.TransactionalRepositories) error {
		if _, err := repositories.Modules().UpdateModule(ctx, module); err != nil {
			return err
		}

		persistedLessons, err := repositories.Lessons().SaveLessons(ctx, lessons)
		if err != nil {
			return err
		}
		savedLessons = persistedLessons
		return nil
	})
	return savedLessons, err
}

func (s *CourseGeneratorService) persistLessonContent(ctx context.Context, lesson domain.Lesson) error {
	return s.withinTx(ctx, func(ctx context.Context, repositories contract.TransactionalRepositories) error {
		if _, err := repositories.Lessons().ReplaceLessonContent(ctx, lesson); err != nil {
			return err
		}
		if _, err := repositories.Exercises().SaveExercises(ctx, lesson.Exercises); err != nil {
			return err
		}
		_, err := repositories.Quizzes().SaveQuizzes(ctx, lesson.Quizzes)
		return err
	})
}

func (s *CourseGeneratorService) transitionCourse(ctx context.Context, course domain.Course, mutate func(course *domain.Course) error) (domain.Course, error) {
	var updatedCourse domain.Course
	err := s.withinTx(ctx, func(ctx context.Context, repositories contract.TransactionalRepositories) error {
		if _, err := repositories.GenerationRequests().FindGenerationRequestForUpdate(ctx, course.RequestID); err != nil {
			return err
		}
		current, err := repositories.Courses().FindCourseByID(ctx, course.ID)
		if err != nil {
			return err
		}
		if current.Status != course.Status {
			updatedCourse = current
			return nil
		}
		course = current
		if err := mutate(&course); err != nil {
			return err
		}
		course.UpdatedAt = s.now()

		updatedCourse, err = repositories.Courses().UpdateCourse(ctx, course)
		return err
	})
	return updatedCourse, err
}
