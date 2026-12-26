package dto

import (
	"encoding/json"

	"github.com/Grimmjow06100/course-ai/backend/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
)

// BriefPromptVersion identifies the pair of brief prompts in stored analyses.
const BriefPromptVersion = "brief-questionnaire-v1"

// BriefQuestionnaireResponse is the first brief computation: a draft and, when
// something important is unknown, the only questionnaire.
type BriefQuestionnaireResponse struct {
	Decision         requirements.AnalysisDecision        `json:"decision"`
	OutOfScopeReason *string                              `json:"outOfScopeReason"`
	WarningMessage   *string                              `json:"warningMessage"`
	Brief            BriefFields                          `json:"brief"`
	Deductions       []brief.FieldDeduction               `json:"deductions"`
	Assumptions      []briefAssumption                    `json:"assumptions"`
	Conflicts        []brief.BriefConflict                `json:"conflicts"`
	Questions        []requirements.QuestionnaireQuestion `json:"questions"`
}

// BriefFinalizeResponse is the second computation. It has no question, so the
// model cannot open another turn.
type BriefFinalizeResponse struct {
	Decision         requirements.AnalysisDecision `json:"decision"`
	OutOfScopeReason *string                       `json:"outOfScopeReason"`
	WarningMessage   *string                       `json:"warningMessage"`
	Brief            BriefFields                   `json:"brief"`
	Deductions       []brief.FieldDeduction        `json:"deductions"`
	Assumptions      []briefAssumption             `json:"assumptions"`
	Conflicts        []brief.BriefConflict         `json:"conflicts"`
}

// BriefFields are the fields of brief.TargetBrief that the model may write. The
// server owns the version, the dates and the resolution.
type BriefFields struct {
	Title           string                     `json:"title"`
	Synopsis        string                     `json:"synopsis"`
	Subject         string                     `json:"subject"`
	Language        brief.CourseLanguage       `json:"language"`
	CurrentLevel    brief.Level                `json:"currentLevel"`
	TargetLevel     brief.Level                `json:"targetLevel"`
	NeedsDiagnostic bool                       `json:"needsDiagnostic"`
	Goals           []string                   `json:"goals"`
	Learner         brief.LearnerProfile       `json:"learner"`
	Prerequisites   []string                   `json:"prerequisites"`
	Scope           brief.ScopeDefinition      `json:"scope"`
	Assessment      brief.AssessmentDefinition `json:"assessment"`
}

type briefAssumption struct {
	Field  brief.BriefFieldPath `json:"field"`
	Value  string               `json:"value"`
	Reason string               `json:"reason"`
}

func (r BriefQuestionnaireResponse) ToContract(raw json.RawMessage) contract.BriefOutput {
	output := BriefFinalizeResponse{Decision: r.Decision, OutOfScopeReason: r.OutOfScopeReason, WarningMessage: r.WarningMessage,
		Brief: r.Brief, Deductions: r.Deductions, Assumptions: r.Assumptions, Conflicts: r.Conflicts}.ToContract(raw)
	if len(r.Questions) > 0 {
		output.Questionnaire = &requirements.Questionnaire{Questions: r.Questions}
	}
	return output
}

func (r BriefFinalizeResponse) ToContract(raw json.RawMessage) contract.BriefOutput {
	assumptions := make([]brief.BriefAssumption, 0, len(r.Assumptions))
	for _, assumption := range r.Assumptions {
		assumptions = append(assumptions, brief.BriefAssumption{Field: assumption.Field, Value: assumption.Value, Reason: assumption.Reason})
	}
	return contract.BriefOutput{
		Decision: r.Decision, DraftBrief: r.Brief.toDomain(), Deductions: r.Deductions, Assumptions: assumptions,
		Conflicts: r.Conflicts, OutOfScopeReason: r.OutOfScopeReason, WarningMessage: r.WarningMessage,
		Raw: raw, PromptVersion: BriefPromptVersion,
	}
}

func (f BriefFields) toDomain() brief.TargetBrief {
	return brief.TargetBrief{
		Title: f.Title, Synopsis: f.Synopsis, Subject: f.Subject, Language: f.Language,
		CurrentLevel: f.CurrentLevel, TargetLevel: f.TargetLevel, Goals: f.Goals, Learner: f.Learner,
		Prerequisites: f.Prerequisites, Scope: f.Scope, Assessment: f.Assessment,
		Resolution: brief.BriefResolution{NeedsDiagnostic: f.NeedsDiagnostic},
	}
}
