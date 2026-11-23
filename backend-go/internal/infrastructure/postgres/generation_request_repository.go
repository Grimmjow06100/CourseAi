package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/Grimmjow06100/course-ai/backend-go/internal/contract"
	dbsqlc "github.com/Grimmjow06100/course-ai/backend-go/internal/db/sqlc"
	"github.com/Grimmjow06100/course-ai/backend-go/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type GenerationRequestRepository struct {
	queries *dbsqlc.Queries
}

func NewGenerationRequestRepository(db DBTX) *GenerationRequestRepository {
	return &GenerationRequestRepository{queries: dbsqlc.New(db)}
}

func (r *GenerationRequestRepository) ListCompletionCandidates(ctx context.Context, limit int) ([]uuid.UUID, error) {
	return r.queries.ListGenerationCompletionCandidates(ctx, int32(limit))
}

func (r *GenerationRequestRepository) SaveGenerationRequest(ctx context.Context, request domain.GenerationRequest) (domain.GenerationRequest, error) {
	if err := request.Validate(); err != nil {
		return domain.GenerationRequest{}, err
	}
	params, err := createGenerationRequestParams(request)
	if err != nil {
		return domain.GenerationRequest{}, err
	}
	if _, err := r.queries.CreateGenerationRequest(ctx, params); err != nil {
		return domain.GenerationRequest{}, err
	}
	if err := r.createRequirementsSession(ctx, *request.RequirementsSession); err != nil {
		return domain.GenerationRequest{}, err
	}
	if request.LatestAnalysis != nil {
		if err := r.ensureAnalysis(ctx, *request.LatestAnalysis); err != nil {
			return domain.GenerationRequest{}, err
		}
	}
	return request, nil
}

func (r *GenerationRequestRepository) UpdateGenerationRequest(ctx context.Context, request domain.GenerationRequest) (domain.GenerationRequest, error) {
	if err := request.Validate(); err != nil {
		return domain.GenerationRequest{}, err
	}
	params, err := updateGenerationRequestParams(request)
	if err != nil {
		return domain.GenerationRequest{}, err
	}
	if _, err := r.queries.UpdateGenerationRequest(ctx, params); err != nil {
		return domain.GenerationRequest{}, mapNoRows(err, ErrGenerationRequestNotFound)
	}
	if err := r.upsertRequirementsSession(ctx, *request.RequirementsSession); err != nil {
		return domain.GenerationRequest{}, err
	}
	if request.LatestAnalysis != nil {
		if err := r.ensureAnalysis(ctx, *request.LatestAnalysis); err != nil {
			return domain.GenerationRequest{}, err
		}
	}
	return request, nil
}

func (r *GenerationRequestRepository) FindGenerationRequestByID(ctx context.Context, id uuid.UUID) (domain.GenerationRequest, error) {
	row, err := r.queries.GetGenerationRequestByID(ctx, id)
	if err != nil {
		return domain.GenerationRequest{}, mapNoRows(err, ErrGenerationRequestNotFound)
	}
	return r.hydrateGenerationRequest(ctx, row)
}

func (r *GenerationRequestRepository) FindGenerationRequestForUpdate(ctx context.Context, id uuid.UUID) (domain.GenerationRequest, error) {
	row, err := r.queries.GetGenerationRequestForUpdate(ctx, id)
	if err != nil {
		return domain.GenerationRequest{}, mapNoRows(err, ErrGenerationRequestNotFound)
	}
	return r.hydrateGenerationRequestForUpdate(ctx, row)
}

func (r *GenerationRequestRepository) FindGenerationRequestByCourseID(ctx context.Context, courseID uuid.UUID) (domain.GenerationRequest, error) {
	row, err := r.queries.GetGenerationRequestByCourseID(ctx, courseID)
	if err != nil {
		return domain.GenerationRequest{}, mapNoRows(err, ErrGenerationRequestNotFound)
	}
	return r.hydrateGenerationRequest(ctx, row)
}

func (r *GenerationRequestRepository) FindGenerationStatusByID(ctx context.Context, id uuid.UUID) (contract.GenerationStatus, error) {
	row, err := r.queries.GetGenerationStatusByID(ctx, id)
	if err != nil {
		return contract.GenerationStatus{}, mapNoRows(err, ErrGenerationRequestNotFound)
	}
	request, err := r.FindGenerationRequestByID(ctx, id)
	if err != nil {
		return contract.GenerationStatus{}, err
	}
	status := generationStatusFromRequest(request)
	status.ContentComplete = row.ContentComplete
	if row.CourseID.Valid {
		courseID := uuid.UUID(row.CourseID.Bytes)
		status.CourseID = &courseID
	}
	if row.CourseStatus != nil {
		courseStatus := domain.CourseGenerationStatus(*row.CourseStatus)
		status.CourseStatus = &courseStatus
	}
	return status, nil
}

func generationStatusFromRequest(request domain.GenerationRequest) contract.GenerationStatus {
	status := contract.GenerationStatus{
		GenerationAttempt: request.GenerationAttempt,
		RequestID:         request.ID,
		PipelineStatus:    request.PipelineStatus,
		CurrentStep:       request.CurrentStep,
		FailureMessage:    request.FailureMessage,
		ConfirmedBrief:    cloneTargetBriefPointer(request.ConfirmedBrief),
	}
	if request.LatestAnalysis != nil {
		status.Analysis = &contract.GenerationAnalysisStatus{
			Version:          request.LatestAnalysis.Version,
			Decision:         request.LatestAnalysis.Decision,
			FieldsToClarify:  append([]domain.BriefFieldPath(nil), request.LatestAnalysis.FieldsToClarify...),
			OutOfScopeReason: cloneStringPointer(request.LatestAnalysis.OutOfScopeReason),
			WarningMessage:   cloneStringPointer(request.LatestAnalysis.WarningMessage),
		}
	}
	if request.RequirementsSession != nil {
		session := request.RequirementsSession
		status.Requirements = contract.RequirementsCollectionStatus{
			Version: session.Version, Status: session.Status, DraftBrief: session.DraftBrief.Clone(),
			MissingRequiredFields: append([]domain.BriefFieldPath(nil), session.MissingRequiredFields...),
			Assumptions:           append([]domain.BriefAssumption(nil), session.Assumptions...),
			Conflicts:             append([]domain.BriefConflict(nil), session.Conflicts...),
		}
		if session.StopReason != nil {
			status.Requirements.StopReason = new(*session.StopReason)
		}
		if session.CurrentRound != nil && session.CurrentRound.Status == domain.QuestionnaireRoundAwaitingAnswer {
			status.Requirements.CurrentQuestionnaire = &contract.ActiveQuestionnaire{
				RoundID: session.CurrentRound.ID, Sequence: session.CurrentRound.Sequence,
				Version:   session.CurrentRound.Version,
				Questions: append([]domain.QuestionnaireQuestion(nil), session.CurrentRound.Questions...),
			}
		}
	}
	return status
}

func (r *GenerationRequestRepository) ListGenerationRequests(ctx context.Context, filters contract.GenerationHistoryFilters) (contract.Page[contract.GenerationSummary], error) {
	pagination := filters.Pagination.Normalize()
	var status *dbsqlc.GenerationPipelineStatus
	if filters.PipelineStatus != nil {
		value := dbsqlc.GenerationPipelineStatus(*filters.PipelineStatus)
		status = &value
	}
	totalItems, err := r.queries.CountGenerationRequestsByOwner(ctx, dbsqlc.CountGenerationRequestsByOwnerParams{
		ClerkUserID: strings.TrimSpace(filters.ClerkUserID), PipelineStatus: status,
	})
	if err != nil {
		return contract.Page[contract.GenerationSummary]{}, err
	}
	rows, err := r.queries.ListGenerationRequestsByOwner(ctx, dbsqlc.ListGenerationRequestsByOwnerParams{
		ClerkUserID: strings.TrimSpace(filters.ClerkUserID), PipelineStatus: status,
		OffsetRows: int32((pagination.Page - 1) * pagination.PageSize), LimitRows: int32(pagination.PageSize),
	})
	if err != nil {
		return contract.Page[contract.GenerationSummary]{}, err
	}
	items := make([]contract.GenerationSummary, 0, len(rows))
	for _, row := range rows {
		summary := contract.GenerationSummary{
			GenerationAttempt: int(row.GenerationAttempt), ContentComplete: row.ContentComplete,
			RequestID: row.RequestID, InitialUserPrompt: row.InitialUserPrompt, Title: row.Title,
			PipelineStatus:     domain.GenerationPipelineStatus(row.PipelineStatus),
			RequirementsStatus: domain.RequirementsSessionStatus(row.RequirementsStatus),
			CurrentStep:        row.CurrentStep, IsOutOfScope: row.IsOutOfScope,
			RequiresUserAction: row.RequiresUserAction, FailureMessage: row.FailureMessage,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		}
		if row.CourseID.Valid {
			courseID := uuid.UUID(row.CourseID.Bytes)
			summary.CourseID = &courseID
		}
		if row.CourseStatus != nil {
			courseStatus := domain.CourseGenerationStatus(*row.CourseStatus)
			summary.CourseStatus = &courseStatus
		}
		items = append(items, summary)
	}
	totalPages := 0
	if totalItems > 0 {
		totalPages = int(math.Ceil(float64(totalItems) / float64(pagination.PageSize)))
	}
	return contract.Page[contract.GenerationSummary]{
		Items: items, Page: pagination.Page, PageSize: pagination.PageSize,
		TotalItems: int(totalItems), TotalPages: totalPages,
		HasNext: pagination.Page < totalPages, HasPrevious: pagination.Page > 1,
	}, nil
}

func (r *GenerationRequestRepository) GetGenerationAdmissionUsage(ctx context.Context, clerkUserID string, createdSince time.Time) (contract.GenerationAdmissionUsage, error) {
	row, err := r.queries.GetGenerationAdmissionUsage(ctx, dbsqlc.GetGenerationAdmissionUsageParams{
		ClerkUserID: strings.TrimSpace(clerkUserID), CreatedSince: createdSince,
	})
	if err != nil {
		return contract.GenerationAdmissionUsage{}, err
	}
	return contract.GenerationAdmissionUsage{ActiveRequests: row.ActiveRequests, DailyRequests: row.DailyRequests, PendingJobs: row.PendingJobs}, nil
}

func (r *GenerationRequestRepository) DeleteGenerationRequest(ctx context.Context, id uuid.UUID) error {
	rows, err := r.queries.DeleteGenerationRequestByID(ctx, id)
	if err != nil {
		return err
	}
	if rows != 1 {
		return contract.ErrGenerationRequestNotFound
	}
	return nil
}

func (r *GenerationRequestRepository) hydrateGenerationRequest(ctx context.Context, row dbsqlc.GenerationRequest) (domain.GenerationRequest, error) {
	sessionRow, err := r.queries.GetRequirementsSessionByRequestID(ctx, row.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return legacyGenerationRequestFromSQLC(row)
		}
		return domain.GenerationRequest{}, err
	}
	session, err := requirementsSessionFromSQLC(sessionRow)
	if err != nil {
		return domain.GenerationRequest{}, err
	}
	return r.requestWithRequirements(ctx, row, session)
}

func (r *GenerationRequestRepository) hydrateGenerationRequestForUpdate(ctx context.Context, row dbsqlc.GenerationRequest) (domain.GenerationRequest, error) {
	sessionRow, err := r.queries.GetRequirementsSessionForUpdate(ctx, row.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return legacyGenerationRequestFromSQLC(row)
		}
		return domain.GenerationRequest{}, err
	}
	session, err := requirementsSessionFromSQLC(sessionRow)
	if err != nil {
		return domain.GenerationRequest{}, err
	}
	return r.requestWithRequirements(ctx, row, session)
}

func (r *GenerationRequestRepository) requestWithRequirements(ctx context.Context, row dbsqlc.GenerationRequest, session domain.RequirementsSession) (domain.GenerationRequest, error) {
	request, err := generationRequestBaseFromSQLC(row)
	if err != nil {
		return domain.GenerationRequest{}, err
	}
	request.RequirementsSession = &session
	if session.LatestAnalysisID != nil {
		analysisRow, err := r.queries.GetLatestGenerationAnalysis(ctx, row.ID)
		if err != nil {
			return domain.GenerationRequest{}, mapNoRows(err, ErrGenerationRequestNotFound)
		}
		analysis, err := generationAnalysisFromSQLC(analysisRow)
		if err != nil {
			return domain.GenerationRequest{}, err
		}
		request.LatestAnalysis = &analysis
	}
	return request, request.Validate()
}

func generationRequestBaseFromSQLC(row dbsqlc.GenerationRequest) (domain.GenerationRequest, error) {
	status, err := domain.ParseGenerationPipelineStatus(string(row.PipelineStatus))
	if err != nil {
		return domain.GenerationRequest{}, err
	}
	request := domain.GenerationRequest{
		GenerationAttempt: int(row.GenerationAttempt), ID: row.ID, ClerkUserID: row.ClerkUserID,
		InitialUserPrompt: row.InitialUserPrompt, PipelineStatus: status, CurrentStep: row.CurrentStep,
		FailureMessage: row.FailureMessage, StartedAt: row.StartedAt, CompletedAt: row.CompletedAt,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
	if len(row.ConfirmedBrief) > 0 && string(row.ConfirmedBrief) != "null" {
		var brief domain.TargetBrief
		if err := json.Unmarshal(row.ConfirmedBrief, &brief); err != nil {
			return domain.GenerationRequest{}, fmt.Errorf("unmarshal confirmed target brief: %w", err)
		}
		request.ConfirmedBrief = &brief
	}
	return request, nil
}

func legacyGenerationRequestFromSQLC(row dbsqlc.GenerationRequest) (domain.GenerationRequest, error) {
	request, err := generationRequestBaseFromSQLC(row)
	if err != nil {
		return domain.GenerationRequest{}, err
	}
	sessionID := uuid.NewSHA1(uuid.NameSpaceOID, []byte("course-ai:requirements:"+row.ID.String()))
	session, err := domain.NewRequirementsSession(sessionID, row.ID, domain.DefaultQuestionnairePolicy(), row.CreatedAt)
	if err != nil {
		return domain.GenerationRequest{}, err
	}
	if request.PipelineStatus == domain.PipelineStatusAwaitingClarification {
		analysisID := uuid.NewSHA1(uuid.NameSpaceOID, []byte("course-ai:legacy-analysis:"+row.ID.String()))
		analysis := domain.GenerationAnalysis{
			ID: analysisID, RequestID: row.ID, Version: 1, BasedOnRequirementsVersion: 1,
			Decision:        domain.AnalysisDecisionAskQuestions,
			FieldsToClarify: []domain.BriefFieldPath{"primaryGoal"}, RawOutput: json.RawMessage(`{"legacy":true}`),
			PromptVersion: "legacy-v1", CompletedAt: row.UpdatedAt,
		}
		session.LatestAnalysisID = &analysisID
		session.MissingRequiredFields = []domain.BriefFieldPath{"primaryGoal"}
		request.LatestAnalysis = &analysis
	}
	request.RequirementsSession = &session
	return request, request.Validate()
}

func createGenerationRequestParams(request domain.GenerationRequest) (dbsqlc.CreateGenerationRequestParams, error) {
	brief, err := marshalTargetBrief(request.ConfirmedBrief)
	if err != nil {
		return dbsqlc.CreateGenerationRequestParams{}, err
	}
	return dbsqlc.CreateGenerationRequestParams{
		GenerationAttempt: int32(request.GenerationAttempt), ID: request.ID, ClerkUserID: request.ClerkUserID,
		InitialUserPrompt: request.InitialUserPrompt, PipelineStatus: dbsqlc.GenerationPipelineStatus(request.PipelineStatus),
		CurrentStep: request.CurrentStep, FailureMessage: request.FailureMessage, StartedAt: request.StartedAt,
		CompletedAt: request.CompletedAt, ConfirmedBrief: brief, CreatedAt: request.CreatedAt, UpdatedAt: request.UpdatedAt,
	}, nil
}

func updateGenerationRequestParams(request domain.GenerationRequest) (dbsqlc.UpdateGenerationRequestParams, error) {
	brief, err := marshalTargetBrief(request.ConfirmedBrief)
	if err != nil {
		return dbsqlc.UpdateGenerationRequestParams{}, err
	}
	return dbsqlc.UpdateGenerationRequestParams{
		GenerationAttempt: int32(request.GenerationAttempt), ClerkUserID: request.ClerkUserID,
		InitialUserPrompt: request.InitialUserPrompt, PipelineStatus: dbsqlc.GenerationPipelineStatus(request.PipelineStatus),
		CurrentStep: request.CurrentStep, FailureMessage: request.FailureMessage, StartedAt: request.StartedAt,
		CompletedAt: request.CompletedAt, ConfirmedBrief: brief, UpdatedAt: request.UpdatedAt, ID: request.ID,
	}, nil
}

func marshalTargetBrief(brief *domain.TargetBrief) (json.RawMessage, error) {
	if brief == nil {
		return nil, nil
	}
	payload, err := json.Marshal(brief)
	if err != nil {
		return nil, fmt.Errorf("marshal confirmed target brief: %w", err)
	}
	return payload, nil
}

func (r *GenerationRequestRepository) createRequirementsSession(ctx context.Context, session domain.RequirementsSession) error {
	payload, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("marshal requirements session: %w", err)
	}
	_, err = r.queries.CreateRequirementsSession(ctx, dbsqlc.CreateRequirementsSessionParams{
		ID: session.ID, RequestID: session.RequestID, Version: int32(session.Version), Status: string(session.Status),
		Payload: payload, CreatedAt: session.CreatedAt, UpdatedAt: session.UpdatedAt,
	})
	return err
}

func (r *GenerationRequestRepository) upsertRequirementsSession(ctx context.Context, session domain.RequirementsSession) error {
	payload, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("marshal requirements session: %w", err)
	}
	_, err = r.queries.UpdateRequirementsSession(ctx, dbsqlc.UpdateRequirementsSessionParams{
		Version: int32(session.Version), Status: string(session.Status), Payload: payload,
		UpdatedAt: session.UpdatedAt, RequestID: session.RequestID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return r.createRequirementsSession(ctx, session)
	}
	return err
}

func (r *GenerationRequestRepository) ensureAnalysis(ctx context.Context, analysis domain.GenerationAnalysis) error {
	payload, err := json.Marshal(analysis)
	if err != nil {
		return fmt.Errorf("marshal generation analysis: %w", err)
	}
	_, err = r.queries.AppendGenerationAnalysis(ctx, dbsqlc.AppendGenerationAnalysisParams{
		ID: analysis.ID, RequestID: analysis.RequestID, Version: int32(analysis.Version),
		BasedOnRequirementsVersion: int32(analysis.BasedOnRequirementsVersion), Decision: string(analysis.Decision),
		Payload: payload, RawOutput: analysis.RawOutput, PromptVersion: analysis.PromptVersion, CompletedAt: analysis.CompletedAt,
	})
	return err
}

func cloneStringPointer(value *string) *string {
	if value == nil {
		return nil
	}
	clone := *value
	return &clone
}

func cloneTargetBriefPointer(value *domain.TargetBrief) *domain.TargetBrief {
	if value == nil {
		return nil
	}
	clone := value.Clone()
	return &clone
}

var _ contract.GenerationRequestRepository = (*GenerationRequestRepository)(nil)
