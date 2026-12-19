package postgres

import (
	"context"

	dbsqlc "github.com/Grimmjow06100/course-ai/backend/internal/db/sqlc"
	"github.com/google/uuid"
)

type OwnershipRepository struct {
	queries *dbsqlc.Queries
}

func NewOwnershipRepository(db DBTX) *OwnershipRepository {
	return &OwnershipRepository{queries: dbsqlc.New(db)}
}

func (r *OwnershipRepository) OwnsGenerationRequest(ctx context.Context, id uuid.UUID, ownerID string) (bool, error) {
	return r.queries.OwnsGenerationRequest(ctx, dbsqlc.OwnsGenerationRequestParams{ID: id, OwnerID: ownerID})
}

func (r *OwnershipRepository) OwnsGenerationJob(ctx context.Context, id uuid.UUID, ownerID string) (bool, error) {
	return r.queries.OwnsGenerationJob(ctx, dbsqlc.OwnsGenerationJobParams{ID: id, OwnerID: ownerID})
}

func (r *OwnershipRepository) OwnsCourse(ctx context.Context, id uuid.UUID, ownerID string) (bool, error) {
	return r.queries.OwnsCourse(ctx, dbsqlc.OwnsCourseParams{ID: id, OwnerID: ownerID})
}

func (r *OwnershipRepository) OwnsModule(ctx context.Context, id uuid.UUID, ownerID string) (bool, error) {
	return r.queries.OwnsModule(ctx, dbsqlc.OwnsModuleParams{ID: id, OwnerID: ownerID})
}

func (r *OwnershipRepository) OwnsLesson(ctx context.Context, id uuid.UUID, ownerID string) (bool, error) {
	return r.queries.OwnsLesson(ctx, dbsqlc.OwnsLessonParams{ID: id, OwnerID: ownerID})
}
