package courseai

import (
	"fmt"
	"strings"

	"github.com/Grimmjow06100/course-ai/backend/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
)

// validateBriefQuestionnaire checks the first brief computation: either a
// complete brief, or a coherent draft with a questionnaire the learner can answer.
func validateBriefQuestionnaire(output contract.BriefOutput, policy requirements.QuestionnairePolicy) error {
	if output.Decision != requirements.AnalysisDecisionAskQuestions {
		if output.Questionnaire != nil {
			return fmt.Errorf("%w: %s with questions", requirements.ErrInvalidAnalysis, output.Decision)
		}
		return validateBriefOutput(output)
	}
	if output.Questionnaire == nil {
		return fmt.Errorf("%w: ask_questions without questions", requirements.ErrInvalidAnalysis)
	}
	if err := validateBriefOutput(output); err != nil {
		return err
	}
	return output.Questionnaire.Validate(policy)
}

// validateFinalBrief checks the second computation: the learner is never asked
// again, and each closed answer is found in the brief.
func validateFinalBrief(output contract.BriefOutput, input contract.BriefFinalizeInput) error {
	if output.Decision == requirements.AnalysisDecisionAskQuestions {
		return fmt.Errorf("%w: the finalization cannot ask questions", requirements.ErrInvalidAnalysis)
	}
	if err := validateBriefOutput(output); err != nil || output.Decision == requirements.AnalysisDecisionOutOfScope {
		return err
	}
	return input.Questionnaire.VerifyAnswers(output.DraftBrief, input.Answers)
}

func validateBriefOutput(output contract.BriefOutput) error {
	if err := output.Decision.Validate(); err != nil {
		return err
	}
	hasReason := output.OutOfScopeReason != nil && strings.TrimSpace(*output.OutOfScopeReason) != ""
	if hasReason != (output.Decision == requirements.AnalysisDecisionOutOfScope) {
		return fmt.Errorf("%w: out of scope reason", requirements.ErrInvalidAnalysis)
	}
	for _, deduction := range output.Deductions {
		if err := deduction.Validate(); err != nil {
			return err
		}
	}
	for _, assumption := range output.Assumptions {
		if err := assumption.Validate(); err != nil {
			return err
		}
	}
	for _, conflict := range output.Conflicts {
		if err := conflict.Validate(); err != nil {
			return err
		}
		if output.Decision == requirements.AnalysisDecisionReadyForConfirmation && !conflict.Resolved {
			return fmt.Errorf("%w: unresolved conflict", brief.ErrInvalidTargetBrief)
		}
	}
	if output.Decision == requirements.AnalysisDecisionReadyForConfirmation {
		return output.DraftBrief.ValidateComplete()
	}
	return output.DraftBrief.ValidateDraft()
}

// validateConfirmedBrief refuses to build a course from a brief that the
// user did not confirm or that does not meet the complete brief contract.
func validateConfirmedBrief(target brief.TargetBrief) error {
	if target.ConfirmedAt == nil || !target.Resolution.ConfirmedByUser {
		return fmt.Errorf("%w: brief is not confirmed", brief.ErrGenerationBriefIncomplete)
	}
	return target.ValidateComplete()
}
