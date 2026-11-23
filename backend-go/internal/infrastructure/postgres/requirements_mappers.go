package postgres

import (
	"encoding/json"
	"fmt"

	dbsqlc "github.com/Grimmjow06100/course-ai/backend-go/internal/db/sqlc"
	"github.com/Grimmjow06100/course-ai/backend-go/internal/domain"
)

func requirementsSessionFromSQLC(row dbsqlc.RequirementsSession) (domain.RequirementsSession, error) {
	var session domain.RequirementsSession
	if err := json.Unmarshal(row.Payload, &session); err != nil {
		return domain.RequirementsSession{}, fmt.Errorf("unmarshal requirements session: %w", err)
	}
	if session.ID != row.ID || session.RequestID != row.RequestID || session.Version != int(row.Version) || string(session.Status) != row.Status {
		return domain.RequirementsSession{}, fmt.Errorf("%w: requirements session metadata mismatch", domain.ErrInvalidRequirementsSession)
	}
	return session, session.Validate()
}

func generationAnalysisFromSQLC(row dbsqlc.GenerationAnalysis) (domain.GenerationAnalysis, error) {
	var analysis domain.GenerationAnalysis
	if err := json.Unmarshal(row.Payload, &analysis); err != nil {
		return domain.GenerationAnalysis{}, fmt.Errorf("unmarshal generation analysis: %w", err)
	}
	if analysis.ID != row.ID || analysis.RequestID != row.RequestID || analysis.Version != int(row.Version) {
		return domain.GenerationAnalysis{}, fmt.Errorf("%w: generation analysis metadata mismatch", domain.ErrInvalidGenerationAnalysis)
	}
	return analysis, analysis.Validate()
}
