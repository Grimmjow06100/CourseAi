package requirements

import (
	"fmt"
	"slices"
)

// AnalysisDecision is the outcome of one brief computation.
type AnalysisDecision string

const (
	AnalysisDecisionAskQuestions         AnalysisDecision = "ask_questions"
	AnalysisDecisionReadyForConfirmation AnalysisDecision = "ready_for_confirmation"
	AnalysisDecisionOutOfScope           AnalysisDecision = "out_of_scope"
)

func (d AnalysisDecision) Validate() error {
	if slices.Contains(analysisDecisionValues, d) {
		return nil
	}
	return fmt.Errorf("%w: decision", ErrInvalidAnalysis)
}
