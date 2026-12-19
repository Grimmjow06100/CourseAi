package domain

import (
	"fmt"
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
	switch d {
	case ScopeDepthOverview, ScopeDepthPractical, ScopeDepthProfessional, ScopeDepthAdvanced:
		return nil
	default:
		return fmt.Errorf("%w: scope depth", ErrInvalidTargetBrief)
	}
}

type ScopeDefinition struct {
	IncludedTopics        []string
	ExcludedTopics        []string
	RequiredTechnologies  []TechnologyRequirement
	ForbiddenTechnologies []string
	Depth                 ScopeDepth
}

type TechnologyRequirement struct {
	Name    string
	Version *string
	Usage   *string
}

type ScheduleMode string

const (
	ScheduleModeFlexible ScheduleMode = "flexible"
	ScheduleModeDeadline ScheduleMode = "deadline"
)

func (m ScheduleMode) Validate() error {
	switch m {
	case ScheduleModeFlexible, ScheduleModeDeadline:
		return nil
	default:
		return fmt.Errorf("%w: schedule mode", ErrInvalidTargetBrief)
	}
}

type LearningPace string

const (
	LearningPaceRelaxed   LearningPace = "relaxed"
	LearningPaceStandard  LearningPace = "standard"
	LearningPaceIntensive LearningPace = "intensive"
)

func (p LearningPace) Validate() error {
	switch p {
	case LearningPaceRelaxed, LearningPaceStandard, LearningPaceIntensive:
		return nil
	default:
		return fmt.Errorf("%w: learning pace", ErrInvalidTargetBrief)
	}
}

type ScheduleConstraints struct {
	Mode                      ScheduleMode
	WeeklyAvailabilityMinutes int
	SessionDurationMinutes    int
	Deadline                  *time.Time
	Pace                      LearningPace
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
	switch f {
	case LearningFormatBalanced, LearningFormatTheory, LearningFormatPractice, LearningFormatProject, LearningFormatAssessment:
		return nil
	default:
		return fmt.Errorf("%w: learning format", ErrInvalidTargetBrief)
	}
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
	switch m {
	case LearningModeExplanation, LearningModeGuidedPractice, LearningModeHandsOn,
		LearningModeTroubleshooting, LearningModeQuiz, LearningModeProject:
		return nil
	default:
		return fmt.Errorf("%w: learning mode", ErrInvalidTargetBrief)
	}
}

type FeedbackMode string

const (
	FeedbackImmediate FeedbackMode = "immediate"
	FeedbackOnDemand  FeedbackMode = "on_demand"
	FeedbackFinal     FeedbackMode = "final"
)

func (m FeedbackMode) Validate() error {
	switch m {
	case FeedbackImmediate, FeedbackOnDemand, FeedbackFinal:
		return nil
	default:
		return fmt.Errorf("%w: feedback mode", ErrInvalidTargetBrief)
	}
}

type PedagogyPreferences struct {
	Format              LearningFormat
	TheoryPracticeRatio *string
	LearningModes       []LearningMode
	ProjectBased        bool
	IncludeQuizzes      bool
	IncludeExercises    bool
	IncludeCodeLabs     bool
	FeedbackMode        FeedbackMode
}

type TechnicalEnvironment struct {
	OperatingSystem   *string
	Architecture      *string
	RuntimeVersions   []RuntimeRequirement
	Tools             []string
	CloudProvider     *string
	Database          *string
	ExecutionMode     *string
	CanInstallTools   bool
	HasInternetAccess bool
}

type RuntimeRequirement struct {
	Name    string
	Version *string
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
	switch m {
	case AssessmentQuiz, AssessmentExercise, AssessmentProject, AssessmentSelfCheck, AssessmentInterview:
		return nil
	default:
		return fmt.Errorf("%w: assessment method", ErrInvalidTargetBrief)
	}
}

type CertificationTarget struct {
	Name         string
	Version      *string
	ReferenceURL *string
}

type AssessmentDefinition struct {
	Methods                 []AssessmentMethod
	SuccessCriteria         []string
	PassingCriteria         []string
	FinalAssessmentRequired bool
	Certification           *CertificationTarget
}

type FinalProjectBrief struct {
	Title          string
	Description    string
	Deliverables   []string
	Constraints    []string
	RequiredSkills []string
}

type CourseConstraints struct {
	AllowedTools        []string
	ForbiddenTools      []string
	AccessibilityNeeds  []string
	SecurityConstraints []string
	ProductionContext   bool
	PrivacyConstraints  []string
	Other               []string
}

type FreshnessRequirements struct {
	RequiresCurrentInformation bool
	ReferenceDate              *time.Time
	OfficialSourcesOnly        bool
	TargetRelease              *string
}
