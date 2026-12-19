package domain

import (
	"fmt"
	"slices"
	"time"
)

type BriefFieldSource string

const (
	BriefFieldSourceExplicit      BriefFieldSource = "explicit"
	BriefFieldSourceClarification BriefFieldSource = "clarification"
	BriefFieldSourceInferred      BriefFieldSource = "inferred"
	BriefFieldSourceDefault       BriefFieldSource = "default"
)

func (s BriefFieldSource) Validate() error {
	if slices.Contains(briefFieldSourceValues, s) {
		return nil
	}
	return fmt.Errorf("%w: brief field source", ErrInvalidGenerationAnalysis)
}

type BriefConfidence string

const (
	BriefConfidenceLow    BriefConfidence = "low"
	BriefConfidenceMedium BriefConfidence = "medium"
	BriefConfidenceHigh   BriefConfidence = "high"
)

func (c BriefConfidence) Validate() error {
	if slices.Contains(briefConfidenceValues, c) {
		return nil
	}
	return fmt.Errorf("%w: brief confidence", ErrInvalidGenerationAnalysis)
}

type BriefFieldEvidence struct {
	FieldPath  BriefFieldPath   `json:"fieldPath"`
	Source     BriefFieldSource `json:"source"`
	Confidence BriefConfidence  `json:"confidence"`
	Confirmed  bool             `json:"confirmed"`
	UpdatedAt  time.Time        `json:"updatedAt"`
}

func (e BriefFieldEvidence) Validate() error {
	if err := e.FieldPath.Validate(); err != nil {
		return err
	}
	if err := e.Source.Validate(); err != nil {
		return err
	}
	if err := e.Confidence.Validate(); err != nil {
		return err
	}
	if e.UpdatedAt.IsZero() {
		return fmt.Errorf("%w: brief evidence timestamp", ErrInvalidTargetBrief)
	}
	return nil
}

type BriefAssumption struct {
	Field          BriefFieldPath `json:"field"`
	Value          string         `json:"value"`
	Reason         string         `json:"reason"`
	AcceptedByUser bool           `json:"acceptedByUser"`
}

func (a BriefAssumption) Validate() error {
	if err := a.Field.Validate(); err != nil {
		return err
	}
	if normalizeText(a.Value) == "" || normalizeText(a.Reason) == "" {
		return fmt.Errorf("%w: brief assumption", ErrInvalidTargetBrief)
	}
	return nil
}

type BriefConflict struct {
	Fields   []BriefFieldPath `json:"fields"`
	Message  string           `json:"message"`
	Resolved bool             `json:"resolved"`
}

func (c BriefConflict) Validate() error {
	fields, err := normalizeBriefFieldPaths(c.Fields)
	if err != nil {
		return err
	}
	if len(fields) == 0 || normalizeText(c.Message) == "" {
		return fmt.Errorf("%w: brief conflict", ErrInvalidTargetBrief)
	}
	if len(fields) != len(c.Fields) {
		return fmt.Errorf("%w: duplicate conflict field", ErrInvalidTargetBrief)
	}
	return nil
}

type BriefResolution struct {
	ConfirmedByUser bool                 `json:"confirmedByUser"`
	NeedsDiagnostic bool                 `json:"needsDiagnostic"`
	Assumptions     []BriefAssumption    `json:"assumptions"`
	Conflicts       []BriefConflict      `json:"conflicts"`
	Evidence        []BriefFieldEvidence `json:"evidence"`
}

func (r BriefResolution) Validate() error {
	for _, assumption := range r.Assumptions {
		if err := assumption.Validate(); err != nil {
			return err
		}
	}
	for _, conflict := range r.Conflicts {
		if err := conflict.Validate(); err != nil {
			return err
		}
	}
	seenEvidence := make(map[BriefFieldPath]struct{}, len(r.Evidence))
	for _, evidence := range r.Evidence {
		if err := evidence.Validate(); err != nil {
			return err
		}
		if _, exists := seenEvidence[evidence.FieldPath]; exists {
			return fmt.Errorf("%w: duplicate evidence field %s", ErrInvalidTargetBrief, evidence.FieldPath)
		}
		seenEvidence[evidence.FieldPath] = struct{}{}
	}
	return nil
}

type TargetBrief struct {
	Version        int            `json:"version"`
	ConfirmedAt    *time.Time     `json:"confirmedAt"`
	Title          string         `json:"title"`
	Synopsis       string         `json:"synopsis"`
	Subject        string         `json:"subject"`
	CurrentLevel   Level          `json:"currentLevel"`
	TargetLevel    Level          `json:"targetLevel"`
	Goals          []string       `json:"goals"`
	PrimaryGoal    string         `json:"primaryGoal"`
	SecondaryGoals []string       `json:"secondaryGoals"`
	Language       CourseLanguage `json:"language"`

	TargetAudience      *string  `json:"targetAudience"`
	TargetRole          *string  `json:"targetRole"`
	ProfessionalContext *string  `json:"professionalContext"`
	UseCase             *string  `json:"useCase"`
	PriorExperience     []string `json:"priorExperience"`
	Prerequisites       []string `json:"prerequisites"`

	Scope        ScopeDefinition       `json:"scope"`
	Schedule     ScheduleConstraints   `json:"schedule"`
	Pedagogy     PedagogyPreferences   `json:"pedagogy"`
	Environment  *TechnicalEnvironment `json:"environment"`
	Assessment   AssessmentDefinition  `json:"assessment"`
	FinalProject *FinalProjectBrief    `json:"finalProject"`
	Constraints  CourseConstraints     `json:"constraints"`
	Freshness    FreshnessRequirements `json:"freshness"`
	Resolution   BriefResolution       `json:"resolution"`
}

// Validate preserves the minimum contract used by the current generation flow.
func (b TargetBrief) Validate() error {
	if err := requireNotBlank("confirmed title", b.Title); err != nil {
		return fmt.Errorf("%w: %v", ErrGenerationBriefIncomplete, err)
	}
	if err := requireNotBlank("confirmed synopsis", b.Synopsis); err != nil {
		return fmt.Errorf("%w: %v", ErrGenerationBriefIncomplete, err)
	}
	if err := b.CurrentLevel.Validate(); err != nil || b.CurrentLevel == LevelUnknown {
		return fmt.Errorf("%w: current level", ErrGenerationBriefIncomplete)
	}
	if err := b.TargetLevel.Validate(); err != nil || b.TargetLevel == LevelUnknown {
		return fmt.Errorf("%w: target level", ErrGenerationBriefIncomplete)
	}
	if len(normalizeStringSlice(b.Goals)) == 0 && normalizeText(b.PrimaryGoal) == "" {
		return fmt.Errorf("%w: goals", ErrGenerationBriefIncomplete)
	}
	if err := b.Language.Validate(); err != nil {
		return fmt.Errorf("%w: language", ErrGenerationBriefIncomplete)
	}
	if err := b.Resolution.Validate(); err != nil {
		return err
	}
	return nil
}

// ValidateDraft validates only fields that may safely be known before the
// questionnaire is complete. Unknown levels, goals and optional context are
// allowed at this stage.
func (b TargetBrief) ValidateDraft() error {
	if b.Title != "" {
		if err := requireNotBlank("draft title", b.Title); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidTargetBrief, err)
		}
	}
	if b.Synopsis != "" {
		if err := requireNotBlank("draft synopsis", b.Synopsis); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidTargetBrief, err)
		}
	}
	if b.CurrentLevel != "" {
		if err := b.CurrentLevel.Validate(); err != nil {
			return err
		}
	}
	if b.TargetLevel != "" {
		if err := b.TargetLevel.Validate(); err != nil {
			return err
		}
	}
	if b.Language != "" {
		if err := b.Language.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// ValidateComplete validates the enriched brief required before a new architecture flow.
func (b TargetBrief) ValidateComplete() error {
	if err := b.Validate(); err != nil {
		return err
	}
	if err := requireNotBlank("brief subject", b.Subject); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidTargetBrief, err)
	}
	if b.TargetAudience == nil || normalizeText(*b.TargetAudience) == "" {
		return fmt.Errorf("%w: target audience", ErrInvalidTargetBrief)
	}
	if len(normalizeStringSlice(b.Assessment.SuccessCriteria)) == 0 {
		return fmt.Errorf("%w: success criteria", ErrInvalidTargetBrief)
	}
	if len(b.Assessment.Methods) == 0 {
		return fmt.Errorf("%w: assessment methods", ErrInvalidTargetBrief)
	}
	if err := b.Scope.Depth.Validate(); err != nil {
		return err
	}
	if err := b.Schedule.Validate(); err != nil {
		return err
	}
	if err := b.Pedagogy.Validate(); err != nil {
		return err
	}
	if err := b.Scope.Validate(); err != nil {
		return err
	}
	if err := b.Assessment.Validate(); err != nil {
		return err
	}
	if err := b.Constraints.Validate(); err != nil {
		return err
	}
	if err := b.validateLevelProgression(); err != nil {
		return err
	}
	if b.RequiresEnvironment() {
		if b.Environment == nil {
			return fmt.Errorf("%w: technical environment", ErrInvalidTargetBrief)
		}
		if err := b.Environment.Validate(); err != nil {
			return err
		}
	} else if b.Environment != nil {
		if err := b.Environment.Validate(); err != nil {
			return err
		}
	}
	if err := b.Freshness.Validate(); err != nil {
		return err
	}
	if b.Pedagogy.ProjectBased || b.Pedagogy.Format == LearningFormatProject {
		if b.FinalProject == nil {
			return fmt.Errorf("%w: final project", ErrInvalidTargetBrief)
		}
		if err := b.FinalProject.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func (b TargetBrief) RequiresEnvironment() bool {
	return b.Pedagogy.ProjectBased ||
		b.Pedagogy.Format == LearningFormatPractice ||
		b.Pedagogy.Format == LearningFormatProject ||
		b.Pedagogy.IncludeCodeLabs ||
		len(b.Scope.RequiredTechnologies) > 0
}

func (b TargetBrief) validateLevelProgression() error {
	current := levelRank(b.CurrentLevel)
	target := levelRank(b.TargetLevel)
	if current == 0 || target == 0 {
		if b.Resolution.NeedsDiagnostic {
			return nil
		}
		return fmt.Errorf("%w: level progression", ErrInvalidTargetBrief)
	}
	if target < current {
		return fmt.Errorf("%w: target level is below current level", ErrInvalidTargetBrief)
	}
	return nil
}

func (b TargetBrief) Clone() TargetBrief {
	clone := b
	clone.ConfirmedAt = cloneTimePointer(b.ConfirmedAt)
	clone.Goals = normalizeStringSlice(b.Goals)
	clone.SecondaryGoals = normalizeStringSlice(b.SecondaryGoals)
	clone.PriorExperience = normalizeStringSlice(b.PriorExperience)
	clone.Prerequisites = normalizeStringSlice(b.Prerequisites)
	clone.Scope.IncludedTopics = normalizeStringSlice(b.Scope.IncludedTopics)
	clone.Scope.ExcludedTopics = normalizeStringSlice(b.Scope.ExcludedTopics)
	clone.Scope.ForbiddenTechnologies = normalizeStringSlice(b.Scope.ForbiddenTechnologies)
	clone.Scope.RequiredTechnologies = cloneTechnologyRequirements(b.Scope.RequiredTechnologies)
	clone.Pedagogy.LearningModes = append([]LearningMode(nil), b.Pedagogy.LearningModes...)
	clone.Assessment.Methods = append([]AssessmentMethod(nil), b.Assessment.Methods...)
	clone.Assessment.SuccessCriteria = normalizeStringSlice(b.Assessment.SuccessCriteria)
	clone.Assessment.PassingCriteria = normalizeStringSlice(b.Assessment.PassingCriteria)
	clone.Constraints = cloneCourseConstraints(b.Constraints)
	clone.Resolution = cloneBriefResolution(b.Resolution)
	clone.TargetAudience = cloneStringPointer(b.TargetAudience)
	clone.TargetRole = cloneStringPointer(b.TargetRole)
	clone.ProfessionalContext = cloneStringPointer(b.ProfessionalContext)
	clone.UseCase = cloneStringPointer(b.UseCase)
	clone.Environment = cloneTechnicalEnvironment(b.Environment)
	clone.FinalProject = cloneFinalProject(b.FinalProject)
	clone.Freshness.ReferenceDate = cloneTimePointer(b.Freshness.ReferenceDate)
	clone.Freshness.TargetRelease = cloneStringPointer(b.Freshness.TargetRelease)
	return clone
}
