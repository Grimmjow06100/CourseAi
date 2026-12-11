package contract

import (
	"context"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/google/uuid"
)

type CourseOrderField string

const (
	CourseOrderByCreatedAt CourseOrderField = "created_at"
	CourseOrderByUpdatedAt CourseOrderField = "updated_at"
	CourseOrderByTitle     CourseOrderField = "title"
	CourseOrderByStatus    CourseOrderField = "status"
)

type CourseFilters struct {
	OwnerID        string
	Status         *domain.CourseGenerationStatus
	Language       *domain.CourseLanguage
	Search         string
	OrderBy        CourseOrderField
	OrderDirection SortDirection
	Pagination     Pagination
}

type CourseRepository interface {
	SaveCourse(ctx context.Context, course domain.Course) (domain.Course, error)
	UpdateCourse(ctx context.Context, course domain.Course) (domain.Course, error)
	FindCourseByID(ctx context.Context, id uuid.UUID) (domain.Course, error)
	FindCourseByRequestID(ctx context.Context, requestID uuid.UUID) (domain.Course, error)
	FindCourseStateByID(ctx context.Context, id uuid.UUID) (domain.Course, error)
	FindCourseStateByRequestID(ctx context.Context, requestID uuid.UUID) (domain.Course, error)
	IsCourseContentComplete(ctx context.Context, id uuid.UUID) (bool, error)
	ListCourses(ctx context.Context, filters CourseFilters) (Page[domain.Course], error)
	DeleteCourse(ctx context.Context, id uuid.UUID) error
	DeleteCourseByRequestID(ctx context.Context, requestID uuid.UUID) error
	DeleteCourseGeneration(ctx context.Context, courseID uuid.UUID) error
}
