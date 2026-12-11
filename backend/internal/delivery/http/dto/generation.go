package dto

import (
	"strings"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/pointer"
	"github.com/google/uuid"
)

type StartGenerationRequest struct {
	Prompt string `json:"prompt" binding:"required,max=4000"`
}

type SubmitRequirementsAnswersRequest struct {
	RoundID             string                       `json:"roundId" binding:"required,uuid"`
	RequirementsVersion int                          `json:"requirementsVersion" binding:"required,min=1"`
	Answers             []QuestionnaireAnswerRequest `json:"answers" binding:"required,min=1,dive"`
}

type QuestionnaireAnswerRequest struct {
	QuestionID      string   `json:"questionId" binding:"required,max=200"`
	SelectedValues  []string `json:"selectedValues" binding:"omitempty,max=5,dive,max=200"`
	Text            *string  `json:"text" binding:"omitempty,max=2000"`
	Number          *int64   `json:"number"`
	DurationMinutes *int     `json:"durationMinutes" binding:"omitempty,min=1"`
	Boolean         *bool    `json:"boolean"`
}

type ConfirmRequirementsRequest struct {
	RequirementsVersion int `json:"requirementsVersion" binding:"required,min=1"`
}

func (r SubmitRequirementsAnswersRequest) ToContract(requestID uuid.UUID) (contract.SubmitRequirementsAnswersParams, error) {
	roundID, err := uuid.Parse(strings.TrimSpace(r.RoundID))
	if err != nil {
		return contract.SubmitRequirementsAnswersParams{}, err
	}
	answers := make([]domain.QuestionnaireAnswer, 0, len(r.Answers))
	for _, answer := range r.Answers {
		answers = append(answers, domain.QuestionnaireAnswer{
			RoundID: roundID, QuestionID: answer.QuestionID,
			SelectedValues: append([]string(nil), answer.SelectedValues...), Text: answer.Text,
			Number: answer.Number, DurationMinutes: answer.DurationMinutes, Boolean: answer.Boolean,
		})
	}
	return contract.SubmitRequirementsAnswersParams{
		RequestID: requestID, RoundID: roundID, RequirementsVersion: r.RequirementsVersion, Answers: answers,
	}, nil
}

type GenerationSummaryResponse struct {
	GenerationAttempt  int       `json:"generationAttempt"`
	ContentComplete    bool      `json:"contentComplete"`
	FailureCode        *string   `json:"failureCode"`
	RequestID          string    `json:"requestId"`
	CourseID           *string   `json:"courseId"`
	InitialUserPrompt  string    `json:"initialUserPrompt"`
	Title              string    `json:"title"`
	PipelineStatus     string    `json:"pipelineStatus"`
	RequirementsStatus string    `json:"requirementsStatus"`
	CourseStatus       *string   `json:"courseStatus"`
	CurrentStep        *string   `json:"currentStep"`
	IsOutOfScope       bool      `json:"isOutOfScope"`
	RequiresUserAction bool      `json:"requiresUserAction"`
	FailureMessage     *string   `json:"failureMessage"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
}

type GenerationStartedResponse struct {
	JobID        string `json:"jobId"`
	RequestID    string `json:"requestId"`
	Status       string `json:"status"`
	JobStatus    string `json:"jobStatus"`
	StatusURL    string `json:"statusUrl"`
	JobStatusURL string `json:"jobStatusUrl"`
	ResultURL    string `json:"resultUrl"`
}

type GenerationJobResponse struct {
	IsCurrent         bool       `json:"isCurrent"`
	OperationVersion  int        `json:"operationVersion"`
	SupersedesJobID   *string    `json:"supersedesJobId"`
	GenerationAttempt int        `json:"generationAttempt"`
	ID                string     `json:"id"`
	RequestID         string     `json:"requestId"`
	ParentJobID       *string    `json:"parentJobId"`
	Kind              string     `json:"kind"`
	Status            string     `json:"status"`
	TargetID          *string    `json:"targetId"`
	Priority          int        `json:"priority"`
	AttemptCount      int        `json:"attemptCount"`
	MaxAttempts       int        `json:"maxAttempts"`
	AvailableAt       time.Time  `json:"availableAt"`
	LockedUntil       *time.Time `json:"lockedUntil"`
	StartedAt         *time.Time `json:"startedAt"`
	CompletedAt       *time.Time `json:"completedAt"`
	LastErrorCode     *string    `json:"lastErrorCode"`
	LastErrorMessage  *string    `json:"lastErrorMessage"`
	CreatedAt         time.Time  `json:"createdAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`
}

type GenerationAnalysisResponse struct {
	Version          int      `json:"version"`
	Decision         string   `json:"decision"`
	FieldsToClarify  []string `json:"fieldsToClarify"`
	OutOfScopeReason *string  `json:"outOfScopeReason"`
	WarningMessage   *string  `json:"warningMessage"`
}

type RequirementsCollectionResponse struct {
	StopReason            *string                      `json:"stopReason"`
	Version               int                          `json:"version"`
	Status                string                       `json:"status"`
	DraftBrief            TargetBriefResponse          `json:"draftBrief"`
	MissingRequiredFields []string                     `json:"missingRequiredFields"`
	Assumptions           []BriefAssumptionResponse    `json:"assumptions"`
	Conflicts             []BriefConflictResponse      `json:"conflicts"`
	CurrentQuestionnaire  *ActiveQuestionnaireResponse `json:"currentQuestionnaire"`
}

type BriefAssumptionResponse struct {
	Field          string `json:"field"`
	Value          string `json:"value"`
	Reason         string `json:"reason"`
	AcceptedByUser bool   `json:"acceptedByUser"`
}

type BriefConflictResponse struct {
	Fields   []string `json:"fields"`
	Message  string   `json:"message"`
	Resolved bool     `json:"resolved"`
}

type ActiveQuestionnaireResponse struct {
	RoundID   string                          `json:"roundId"`
	Sequence  int                             `json:"sequence"`
	Version   int                             `json:"version"`
	Questions []QuestionnaireQuestionResponse `json:"questions"`
}

type QuestionnaireQuestionResponse struct {
	ID           string                        `json:"id"`
	TargetFields []string                      `json:"targetFields"`
	Type         string                        `json:"type"`
	Question     string                        `json:"question"`
	Required     bool                          `json:"required"`
	Priority     int                           `json:"priority"`
	Options      []QuestionnaireOptionResponse `json:"options"`
	DependsOn    *QuestionConditionResponse    `json:"dependsOn"`
	MaxAnswers   int                           `json:"maxAnswers"`
	MaxLength    int                           `json:"maxLength"`
}

type QuestionnaireOptionResponse struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type QuestionConditionResponse struct {
	QuestionID    string   `json:"questionId"`
	AllowedValues []string `json:"allowedValues"`
}

type GenerationActionRequiredResponse struct {
	Type                string  `json:"type"`
	URL                 string  `json:"url"`
	RequirementsVersion int     `json:"requirementsVersion"`
	RoundID             *string `json:"roundId"`
}

type GenerationStatusResponse struct {
	GenerationAttempt int                               `json:"generationAttempt"`
	ContentComplete   bool                              `json:"contentComplete"`
	FailureCode       *string                           `json:"failureCode"`
	RequestID         string                            `json:"requestId"`
	CourseID          *string                           `json:"courseId"`
	PipelineStatus    string                            `json:"pipelineStatus"`
	CourseStatus      *string                           `json:"courseStatus"`
	CurrentStep       *string                           `json:"currentStep"`
	FailureMessage    *string                           `json:"failureMessage"`
	Analysis          *GenerationAnalysisResponse       `json:"analysis"`
	Requirements      RequirementsCollectionResponse    `json:"requirements"`
	ConfirmedBrief    *TargetBriefResponse              `json:"confirmedBrief"`
	ActionRequired    *GenerationActionRequiredResponse `json:"actionRequired"`
}

type GenerationResultResponse struct {
	Request GenerationRequestResponse `json:"request"`
	Course  CourseResponse            `json:"course"`
}

type GenerationRequestResponse struct {
	GenerationAttempt int                            `json:"generationAttempt"`
	ID                string                         `json:"id"`
	InitialUserPrompt string                         `json:"initialUserPrompt"`
	PipelineStatus    string                         `json:"pipelineStatus"`
	CurrentStep       *string                        `json:"currentStep"`
	FailureMessage    *string                        `json:"failureMessage"`
	StartedAt         *time.Time                     `json:"startedAt"`
	CompletedAt       *time.Time                     `json:"completedAt"`
	Analysis          *GenerationAnalysisResponse    `json:"analysis"`
	Requirements      RequirementsCollectionResponse `json:"requirements"`
	ConfirmedBrief    *TargetBriefResponse           `json:"confirmedBrief"`
	CreatedAt         time.Time                      `json:"createdAt"`
	UpdatedAt         time.Time                      `json:"updatedAt"`
}

func GenerationPageFromContract(page contract.Page[contract.GenerationSummary]) PageResponse[GenerationSummaryResponse] {
	items := make([]GenerationSummaryResponse, 0, len(page.Items))
	for _, summary := range page.Items {
		items = append(items, GenerationSummaryResponse{
			GenerationAttempt: summary.GenerationAttempt, ContentComplete: summary.ContentComplete,
			FailureCode: generationFailureCode(summary.PipelineStatus, summary.ContentComplete),
			RequestID:   summary.RequestID.String(), CourseID: pointer.Map(summary.CourseID, uuid.UUID.String),
			InitialUserPrompt: summary.InitialUserPrompt, Title: summary.Title,
			PipelineStatus: string(summary.PipelineStatus), RequirementsStatus: string(summary.RequirementsStatus),
			CourseStatus: pointer.Map(summary.CourseStatus, func(value domain.CourseGenerationStatus) string { return string(value) }),
			CurrentStep:  summary.CurrentStep, IsOutOfScope: summary.IsOutOfScope,
			RequiresUserAction: summary.RequiresUserAction, FailureMessage: publicGenerationFailure(summary.FailureMessage),
			CreatedAt: summary.CreatedAt, UpdatedAt: summary.UpdatedAt,
		})
	}
	return PageResponse[GenerationSummaryResponse]{
		Items: items, Page: page.Page, PageSize: page.PageSize, TotalItems: page.TotalItems,
		TotalPages: page.TotalPages, HasNext: page.HasNext, HasPrevious: page.HasPrevious,
	}
}

func GenerationStartedFromContract(started contract.GenerationStarted) GenerationStartedResponse {
	requestID, jobID := started.RequestID.String(), started.JobID.String()
	generationURL := "/api/generations/" + requestID
	return GenerationStartedResponse{
		JobID: jobID, RequestID: requestID, Status: string(started.Status),
		JobStatus: string(started.JobStatus), StatusURL: generationURL + "/status",
		JobStatusURL: "/api/generation-jobs/" + jobID, ResultURL: generationURL + "/result",
	}
}

func GenerationJobFromDomain(job domain.GenerationJob) GenerationJobResponse {
	return GenerationJobResponse{
		IsCurrent: job.IsCurrent, OperationVersion: job.OperationVersion,
		SupersedesJobID: pointer.Map(job.SupersedesJobID, uuid.UUID.String), GenerationAttempt: job.GenerationAttempt,
		ID: job.ID.String(), RequestID: job.RequestID.String(), ParentJobID: pointer.Map(job.ParentJobID, uuid.UUID.String),
		Kind: string(job.Kind), Status: string(job.Status), TargetID: pointer.Map(job.TargetID, uuid.UUID.String),
		Priority: job.Priority, AttemptCount: job.AttemptCount, MaxAttempts: job.MaxAttempts,
		AvailableAt: job.AvailableAt, LockedUntil: job.LockedUntil, StartedAt: job.StartedAt,
		CompletedAt: job.CompletedAt, LastErrorCode: job.LastErrorCode,
		LastErrorMessage: publicGenerationFailure(job.LastErrorMessage), CreatedAt: job.CreatedAt, UpdatedAt: job.UpdatedAt,
	}
}

func GenerationStatusFromContract(status contract.GenerationStatus) GenerationStatusResponse {
	response := GenerationStatusResponse{
		GenerationAttempt: status.GenerationAttempt, ContentComplete: status.ContentComplete,
		FailureCode: generationFailureCode(status.PipelineStatus, status.ContentComplete),
		RequestID:   status.RequestID.String(), CourseID: pointer.Map(status.CourseID, uuid.UUID.String),
		PipelineStatus: string(status.PipelineStatus),
		CourseStatus:   pointer.Map(status.CourseStatus, func(value domain.CourseGenerationStatus) string { return string(value) }),
		CurrentStep:    status.CurrentStep, FailureMessage: publicGenerationFailure(status.FailureMessage),
		Analysis: analysisResponse(status.Analysis), Requirements: requirementsResponse(status.Requirements),
		ConfirmedBrief: targetBriefResponse(status.ConfirmedBrief),
	}
	if status.ActionRequired != nil {
		action := status.ActionRequired
		var url string
		switch action.Type {
		case contract.GenerationActionSubmitAnswers:
			url = "/api/generations/" + response.RequestID + "/requirements/answers"
		case contract.GenerationActionConfirmBrief:
			url = "/api/generations/" + response.RequestID + "/requirements/confirm"
		}
		response.ActionRequired = &GenerationActionRequiredResponse{
			Type: string(action.Type), URL: url,
			RequirementsVersion: action.RequirementsVersion,
			RoundID:             pointer.Map(action.RoundID, uuid.UUID.String),
		}
	}
	return response
}

func GenerationResultFromContract(result contract.GenerationResult) GenerationResultResponse {
	return GenerationResultResponse{Request: GenerationRequestFromDomain(result.Request), Course: CourseFromDomain(result.Course)}
}

func GenerationRequestFromDomain(request domain.GenerationRequest) GenerationRequestResponse {
	status := generationStatusFromRequestDomain(request)
	return GenerationRequestResponse{
		GenerationAttempt: request.GenerationAttempt, ID: request.ID.String(), InitialUserPrompt: request.InitialUserPrompt,
		PipelineStatus: string(request.PipelineStatus), CurrentStep: request.CurrentStep,
		FailureMessage: publicGenerationFailure(request.FailureMessage), StartedAt: request.StartedAt, CompletedAt: request.CompletedAt,
		Analysis: status.Analysis, Requirements: status.Requirements, ConfirmedBrief: targetBriefResponse(request.ConfirmedBrief),
		CreatedAt: request.CreatedAt, UpdatedAt: request.UpdatedAt,
	}
}

func generationStatusFromRequestDomain(request domain.GenerationRequest) GenerationStatusResponse {
	var analysis *contract.GenerationAnalysisStatus
	if request.LatestAnalysis != nil {
		analysis = &contract.GenerationAnalysisStatus{
			Version: request.LatestAnalysis.Version, Decision: request.LatestAnalysis.Decision,
			FieldsToClarify:  request.LatestAnalysis.FieldsToClarify,
			OutOfScopeReason: request.LatestAnalysis.OutOfScopeReason, WarningMessage: request.LatestAnalysis.WarningMessage,
		}
	}
	requirements := contract.RequirementsCollectionStatus{}
	if request.RequirementsSession != nil {
		session := request.RequirementsSession
		requirements = contract.RequirementsCollectionStatus{
			Version: session.Version, Status: session.Status, DraftBrief: session.DraftBrief, StopReason: session.StopReason,
			MissingRequiredFields: session.MissingRequiredFields, Assumptions: session.Assumptions, Conflicts: session.Conflicts,
		}
		if session.CurrentRound != nil && session.CurrentRound.Status == domain.QuestionnaireRoundAwaitingAnswer {
			requirements.CurrentQuestionnaire = &contract.ActiveQuestionnaire{
				RoundID: session.CurrentRound.ID, Sequence: session.CurrentRound.Sequence,
				Version: session.CurrentRound.Version, Questions: session.CurrentRound.Questions,
			}
		}
	}
	return GenerationStatusResponse{Analysis: analysisResponse(analysis), Requirements: requirementsResponse(requirements)}
}

func analysisResponse(analysis *contract.GenerationAnalysisStatus) *GenerationAnalysisResponse {
	if analysis == nil {
		return nil
	}
	fields := make([]string, len(analysis.FieldsToClarify))
	for index, field := range analysis.FieldsToClarify {
		fields[index] = string(field)
	}
	return &GenerationAnalysisResponse{
		Version: analysis.Version, Decision: string(analysis.Decision), FieldsToClarify: fields,
		OutOfScopeReason: analysis.OutOfScopeReason, WarningMessage: analysis.WarningMessage,
	}
}

func requirementsResponse(requirements contract.RequirementsCollectionStatus) RequirementsCollectionResponse {
	missing := make([]string, len(requirements.MissingRequiredFields))
	for index, field := range requirements.MissingRequiredFields {
		missing[index] = string(field)
	}
	assumptions := make([]BriefAssumptionResponse, 0, len(requirements.Assumptions))
	for _, assumption := range requirements.Assumptions {
		assumptions = append(assumptions, BriefAssumptionResponse{
			Field: string(assumption.Field), Value: assumption.Value, Reason: assumption.Reason, AcceptedByUser: assumption.AcceptedByUser,
		})
	}
	conflicts := make([]BriefConflictResponse, 0, len(requirements.Conflicts))
	for _, conflict := range requirements.Conflicts {
		fields := make([]string, len(conflict.Fields))
		for index, field := range conflict.Fields {
			fields[index] = string(field)
		}
		conflicts = append(conflicts, BriefConflictResponse{Fields: fields, Message: conflict.Message, Resolved: conflict.Resolved})
	}
	response := RequirementsCollectionResponse{
		Version: requirements.Version, Status: string(requirements.Status), DraftBrief: targetBriefResponseValue(requirements.DraftBrief),
		MissingRequiredFields: missing, Assumptions: assumptions, Conflicts: conflicts,
	}
	if requirements.StopReason != nil {
		response.StopReason = new(string(*requirements.StopReason))
	}
	if requirements.CurrentQuestionnaire != nil {
		response.CurrentQuestionnaire = &ActiveQuestionnaireResponse{
			RoundID: requirements.CurrentQuestionnaire.RoundID.String(), Sequence: requirements.CurrentQuestionnaire.Sequence,
			Version:   requirements.CurrentQuestionnaire.Version,
			Questions: questionnaireQuestionsResponse(requirements.CurrentQuestionnaire.Questions),
		}
	}
	return response
}

func questionnaireQuestionsResponse(questions []domain.QuestionnaireQuestion) []QuestionnaireQuestionResponse {
	responses := make([]QuestionnaireQuestionResponse, 0, len(questions))
	for _, question := range questions {
		targetFields := make([]string, len(question.TargetFields))
		for index, field := range question.TargetFields {
			targetFields[index] = string(field)
		}
		options := make([]QuestionnaireOptionResponse, 0, len(question.Options))
		for _, option := range question.Options {
			options = append(options, QuestionnaireOptionResponse{Value: option.Value, Label: option.Label})
		}
		response := QuestionnaireQuestionResponse{
			ID: question.ID, TargetFields: targetFields, Type: string(question.Type), Question: question.Question,
			Required: question.Required, Priority: question.Priority, Options: options,
			MaxAnswers: question.MaxAnswers, MaxLength: question.MaxLength,
		}
		if question.DependsOn != nil {
			response.DependsOn = &QuestionConditionResponse{
				QuestionID:    question.DependsOn.QuestionID,
				AllowedValues: append([]string(nil), question.DependsOn.AllowedValues...),
			}
		}
		responses = append(responses, response)
	}
	return responses
}

func publicGenerationFailure(message *string) *string {
	if message == nil {
		return nil
	}
	publicMessage := "generation failed; retry the operation or contact support with the request id"
	return &publicMessage
}

func generationFailureCode(status domain.GenerationPipelineStatus, complete bool) *string {
	if status != domain.PipelineStatusFailed {
		return nil
	}
	code := "generation_failed"
	if complete {
		code = "finalization_failed"
	}
	return &code
}
