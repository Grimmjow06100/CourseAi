package courseai

import (
	"fmt"
	"strings"

	"github.com/Grimmjow06100/course-ai/backend/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/requirements"
)

// validateAnalysisOutput applies the domain rules of the target brief to one
// analysis turn: a draft must be coherent, and a brief proposed for
// confirmation must be complete. Questionnaire budgets stay with the API.
func validateAnalysisOutput(output contract.RequirementsAnalysisOutput) error {
	if err := output.Decision.Validate(); err != nil {
		return err
	}
	for _, proposal := range output.ProposedChanges {
		if err := proposal.Validate(); err != nil {
			return err
		}
	}
	for _, field := range output.FieldsToClarify {
		if err := field.Validate(); err != nil {
			return err
		}
	}
	hasReason := output.OutOfScopeReason != nil && strings.TrimSpace(*output.OutOfScopeReason) != ""
	switch output.Decision {
	case requirements.AnalysisDecisionAskQuestions:
		if len(output.FieldsToClarify) == 0 || output.Questionnaire == nil || hasReason {
			return fmt.Errorf("%w: ask_questions state", requirements.ErrInvalidGenerationAnalysis)
		}
	case requirements.AnalysisDecisionReadyForConfirmation:
		if len(output.FieldsToClarify) > 0 || hasReason {
			return fmt.Errorf("%w: ready_for_confirmation state", requirements.ErrInvalidGenerationAnalysis)
		}
	case requirements.AnalysisDecisionOutOfScope:
		if !hasReason || len(output.FieldsToClarify) > 0 {
			return fmt.Errorf("%w: out_of_scope state", requirements.ErrInvalidGenerationAnalysis)
		}
	}
	return output.Update.Validate(output.Decision)
}

// validateConfirmedBrief refuses to build a course from a brief that the
// user did not confirm or that does not meet the complete brief contract.
func validateConfirmedBrief(target brief.TargetBrief) error {
	if target.ConfirmedAt == nil || !target.Resolution.ConfirmedByUser {
		return fmt.Errorf("%w: brief is not confirmed", brief.ErrGenerationBriefIncomplete)
	}
	return target.ValidateComplete()
}
