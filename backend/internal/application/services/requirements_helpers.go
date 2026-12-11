package services

import (
	"fmt"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/google/uuid"
)

func normalizeStructureParams(params contract.GenerateStructureParams) (contract.GenerateStructureParams, error) {
	if params.RequestID == uuid.Nil {
		return contract.GenerateStructureParams{}, fmt.Errorf("%w: generation request id", domain.ErrBlankField)
	}
	return params, nil
}

func requestHasAnalysis(request domain.GenerationRequest) bool {
	return request.LatestAnalysis != nil
}

func requirementsAnalysisJobKey(request domain.GenerationRequest) string {
	version := 1
	if request.RequirementsSession != nil {
		version = request.RequirementsSession.Version
	}
	return fmt.Sprintf("requirements_analysis:%s:v%d", request.ID, version)
}
