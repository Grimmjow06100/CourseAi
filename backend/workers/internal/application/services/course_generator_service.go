package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
)

const (
	stepAnalysis          = "analysis"
	stepArchitecture      = "architecture_generation"
	stepLessonPlan        = "lesson_plan_generation"
	stepLessonContent     = "lesson_content_generation"
	stepGenerationSuccess = "generation_completed"
)

var (
	ErrCourseGeneratorDependency = fmt.Errorf("course generator service: %w", contract.ErrServiceDependency)
	ErrMissingGeneratedCourse    = errors.New("AI generator returned no course")
	ErrMissingGeneratedModules   = errors.New("AI generator returned no modules")
	ErrMissingGeneratedLessons   = errors.New("AI generator returned no lessons")
	ErrMissingGeneratedContent   = errors.New("AI generator returned no lesson content")
)

type CourseGeneratorConfig struct {
	MaxPendingJobs int64
}

type CourseGeneratorService struct {
	ai     contract.CourseAIGenerator
	uow    contract.UnitOfWork
	clock  contract.Clock
	config CourseGeneratorConfig
}

func NewCourseGeneratorService(
	ai contract.CourseAIGenerator,
	uow contract.UnitOfWork,
	clock contract.Clock,
	config CourseGeneratorConfig,
) *CourseGeneratorService {
	if config.MaxPendingJobs == 0 {
		config.MaxPendingJobs = 500
	}
	return &CourseGeneratorService{
		ai:     ai,
		uow:    uow,
		clock:  clock,
		config: config,
	}
}

func (s *CourseGeneratorService) validateDependencies() error {
	if s == nil || s.uow == nil {
		return ErrCourseGeneratorDependency
	}
	return nil
}

func (s *CourseGeneratorService) validateExecutionDependencies() error {
	if err := s.validateDependencies(); err != nil {
		return err
	}
	if s.ai == nil {
		return ErrCourseGeneratorDependency
	}
	return nil
}

func (s *CourseGeneratorService) now() time.Time {
	if s == nil || s.clock == nil {
		return time.Now()
	}
	return s.clock.Now()
}
