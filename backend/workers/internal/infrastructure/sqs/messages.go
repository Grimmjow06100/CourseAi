package sqs

import (
	"encoding/json"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain/job"
	"github.com/google/uuid"
)

const resultProtocolVersion = 2
const maxPayloadSize = 256 * 1024

type command struct {
	Version     int       `json:"version"`
	JobID       uuid.UUID `json:"jobId"`
	RequestID   uuid.UUID `json:"requestId"`
	Kind        job.Kind  `json:"kind"`
	DispatchSeq int64     `json:"dispatchSeq"`
	// ExpiresAt is when the API stops waiting for this attempt.
	ExpiresAt time.Time       `json:"expiresAt,omitzero"`
	Input     json.RawMessage `json:"input"`
}

type computationResult struct {
	Version     int       `json:"version"`
	JobID       uuid.UUID `json:"jobId"`
	RequestID   uuid.UUID `json:"requestId"`
	Kind        job.Kind  `json:"kind"`
	DispatchSeq int64     `json:"dispatchSeq"`
	Status      string    `json:"status"`
	Output      any       `json:"output,omitempty"`
	ErrorCode   string    `json:"errorCode,omitempty"`
	Retryable   bool      `json:"retryable"`
}
