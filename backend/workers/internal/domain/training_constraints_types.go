package domain

import (
	"fmt"
	"slices"
	"time"
)

type ScopeDepth string

const (
	ScopeDepthOverview     ScopeDepth = "overview"
	ScopeDepthPractical    ScopeDepth = "practical"
	ScopeDepthProfessional ScopeDepth = "professional"
	ScopeDepthAdvanced     ScopeDepth = "advanced"
)

func (d ScopeDepth) Validate() error {
	if slices.Contains(scopeDepthValues, d) {
		return nil
	}
	return fmt.Errorf("%w: scope depth", ErrInvalidTargetBrief)
}

type ScopeDefinition struct {
	IncludedTopics        []string                `json:"includedTopics"`
	ExcludedTopics        []string                `json:"excludedTopics"`
	RequiredTechnologies  []TechnologyRequirement `json:"requiredTechnologies"`
	ForbiddenTechnologies []string                `json:"forbiddenTechnologies"`
	Depth                 ScopeDepth              `json:"depth"`
}

type TechnologyRequirement struct {
	Name    string  `json:"name"`
	Version *string `json:"version"`
	Usage   *string `json:"usage"`
}

type ScheduleMode string

const (
	ScheduleModeFlexible ScheduleMode = "flexible"
	ScheduleModeDeadline ScheduleMode = "deadline"
)

func (m ScheduleMode) Validate() error {
	if slices.Contains(scheduleModeValues, m) {
		return nil
	}
	return fmt.Errorf("%w: schedule mode", ErrInvalidTargetBrief)
}

type LearningPace string

const (
	LearningPaceRelaxed   LearningPace = "relaxed"
	LearningPaceStandard  LearningPace = "standard"
	LearningPaceIntensive LearningPace = "intensive"
)

func (p LearningPace) Validate() error {
	if slices.Contains(learningPaceValues, p) {
		return nil
	}
	return fmt.Errorf("%w: learning pace", ErrInvalidTargetBrief)
}

type ScheduleConstraints struct {
	Mode                      ScheduleMode `json:"mode"`
	WeeklyAvailabilityMinutes int          `json:"weeklyAvailabilityMinutes"`
	SessionDurationMinutes    int          `json:"sessionDurationMinutes"`
	Deadline                  *time.Time   `json:"deadline"`
	Pace                      LearningPace `json:"pace"`
}

type LearningFormat string

const (
	LearningFormatBalanced   LearningFormat = "balanced"
	LearningFormatTheory     LearningFormat = "theory"
	LearningFormatPractice   LearningFormat = "practice"
	LearningFormatProject    LearningFormat = "project"
	LearningFormatAssessment LearningFormat = "assessment"
)

func (f LearningFormat) Validate() error {
	if slices.Contains(learningFormatValues, f) {
		return nil
	}
	return fmt.Errorf("%w: learning format", ErrInvalidTargetBrief)
}

type LearningMode string

const (
	LearningModeExplanation     LearningMode = "explanation"
	LearningModeGuidedPractice  LearningMode = "guided_practice"
	LearningModeHandsOn         LearningMode = "hands_on"
	LearningModeTroubleshooting LearningMode = "troubleshooting"
	LearningModeQuiz            LearningMode = "quiz"
	LearningModeProject         LearningMode = "project"
)

func (m LearningMode) Validate() error {
	if slices.Contains(learningModeValues, m) {
		return nil
	}
	return fmt.Errorf("%w: learning mode", ErrInvalidTargetBrief)
}

type FeedbackMode string

const (
	FeedbackImmediate FeedbackMode = "immediate"
	FeedbackOnDemand  FeedbackMode = "on_demand"
	FeedbackFinal     FeedbackMode = "final"
)

func (m FeedbackMode) Validate() error {
	if slices.Contains(feedbackModeValues, m) {
		return nil
	}
	return fmt.Errorf("%w: feedback mode", ErrInvalidTargetBrief)
}

type PedagogyPreferences struct {
	Format              LearningFormat `json:"format"`
	TheoryPracticeRatio *string        `json:"theoryPracticeRatio"`
	LearningModes       []LearningMode `json:"learningModes"`
	ProjectBased        bool           `json:"projectBased"`
	IncludeQuizzes      bool           `json:"includeQuizzes"`
	IncludeExercises    bool           `json:"includeExercises"`
	IncludeCodeLabs     bool           `json:"includeCodeLabs"`
	FeedbackMode        FeedbackMode   `json:"feedbackMode"`
}

type TechnicalEnvironment struct {
	OperatingSystem   *string              `json:"operatingSystem"`
	Architecture      *string              `json:"architecture"`
	RuntimeVersions   []RuntimeRequirement `json:"runtimeVersions"`
	Tools             []string             `json:"tools"`
	CloudProvider     *string              `json:"cloudProvider"`
	Database          *string              `json:"database"`
	ExecutionMode     *string              `json:"executionMode"`
	CanInstallTools   bool                 `json:"canInstallTools"`
	HasInternetAccess bool                 `json:"hasInternetAccess"`
}

type RuntimeRequirement struct {
	Name    string  `json:"name"`
	Version *string `json:"version"`
}

type AssessmentMethod string

const (
	AssessmentQuiz      AssessmentMethod = "quiz"
	AssessmentExercise  AssessmentMethod = "exercise"
	AssessmentProject   AssessmentMethod = "project"
	AssessmentSelfCheck AssessmentMethod = "self_check"
	AssessmentInterview AssessmentMethod = "interview"
)

func (m AssessmentMethod) Validate() error {
	if slices.Contains(assessmentMethodValues, m) {
		return nil
	}
	return fmt.Errorf("%w: assessment method", ErrInvalidTargetBrief)
}

type CertificationTarget struct {
	Name         string  `json:"name"`
	Version      *string `json:"version"`
	ReferenceURL *string `json:"referenceUrl"`
}

type AssessmentDefinition struct {
	Methods                 []AssessmentMethod   `json:"methods"`
	SuccessCriteria         []string             `json:"successCriteria"`
	PassingCriteria         []string             `json:"passingCriteria"`
	FinalAssessmentRequired bool                 `json:"finalAssessmentRequired"`
	Certification           *CertificationTarget `json:"certification"`
}

type FinalProjectBrief struct {
	Title          string   `json:"title"`
	Description    string   `json:"description"`
	Deliverables   []string `json:"deliverables"`
	Constraints    []string `json:"constraints"`
	RequiredSkills []string `json:"requiredSkills"`
}

type CourseConstraints struct {
	AllowedTools        []string `json:"allowedTools"`
	ForbiddenTools      []string `json:"forbiddenTools"`
	AccessibilityNeeds  []string `json:"accessibilityNeeds"`
	SecurityConstraints []string `json:"securityConstraints"`
	ProductionContext   bool     `json:"productionContext"`
	PrivacyConstraints  []string `json:"privacyConstraints"`
	Other               []string `json:"other"`
}

type FreshnessRequirements struct {
	RequiresCurrentInformation bool       `json:"requiresCurrentInformation"`
	ReferenceDate              *time.Time `json:"referenceDate"`
	OfficialSourcesOnly        bool       `json:"officialSourcesOnly"`
	TargetRelease              *string    `json:"targetRelease"`
}
