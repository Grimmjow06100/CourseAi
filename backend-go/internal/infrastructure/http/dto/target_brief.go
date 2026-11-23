package dto

import (
	"time"

	"github.com/Grimmjow06100/course-ai/backend-go/internal/domain"
)

type TargetBriefResponse struct {
	Version             int                           `json:"version"`
	ConfirmedAt         *time.Time                    `json:"confirmedAt"`
	Title               string                        `json:"title"`
	Synopsis            string                        `json:"synopsis"`
	Subject             string                        `json:"subject"`
	CurrentLevel        string                        `json:"currentLevel"`
	TargetLevel         string                        `json:"targetLevel"`
	Goals               []string                      `json:"goals"`
	PrimaryGoal         string                        `json:"primaryGoal"`
	SecondaryGoals      []string                      `json:"secondaryGoals"`
	Language            string                        `json:"language"`
	TargetAudience      *string                       `json:"targetAudience"`
	TargetRole          *string                       `json:"targetRole"`
	ProfessionalContext *string                       `json:"professionalContext"`
	UseCase             *string                       `json:"useCase"`
	PriorExperience     []string                      `json:"priorExperience"`
	Prerequisites       []string                      `json:"prerequisites"`
	Scope               ScopeDefinitionResponse       `json:"scope"`
	Schedule            ScheduleConstraintsResponse   `json:"schedule"`
	Pedagogy            PedagogyPreferencesResponse   `json:"pedagogy"`
	Environment         *TechnicalEnvironmentResponse `json:"environment"`
	Assessment          AssessmentDefinitionResponse  `json:"assessment"`
	FinalProject        *FinalProjectBriefResponse    `json:"finalProject"`
	Constraints         CourseConstraintsResponse     `json:"constraints"`
	Freshness           FreshnessRequirementsResponse `json:"freshness"`
	Resolution          BriefResolutionResponse       `json:"resolution"`
}

type ScopeDefinitionResponse struct {
	IncludedTopics        []string                        `json:"includedTopics"`
	ExcludedTopics        []string                        `json:"excludedTopics"`
	RequiredTechnologies  []TechnologyRequirementResponse `json:"requiredTechnologies"`
	ForbiddenTechnologies []string                        `json:"forbiddenTechnologies"`
	Depth                 string                          `json:"depth"`
}

type TechnologyRequirementResponse struct {
	Name    string  `json:"name"`
	Version *string `json:"version"`
	Usage   *string `json:"usage"`
}

type ScheduleConstraintsResponse struct {
	Mode                      string     `json:"mode"`
	WeeklyAvailabilityMinutes int        `json:"weeklyAvailabilityMinutes"`
	SessionDurationMinutes    int        `json:"sessionDurationMinutes"`
	Deadline                  *time.Time `json:"deadline"`
	Pace                      string     `json:"pace"`
}

type PedagogyPreferencesResponse struct {
	Format              string   `json:"format"`
	TheoryPracticeRatio *string  `json:"theoryPracticeRatio"`
	LearningModes       []string `json:"learningModes"`
	ProjectBased        bool     `json:"projectBased"`
	IncludeQuizzes      bool     `json:"includeQuizzes"`
	IncludeExercises    bool     `json:"includeExercises"`
	IncludeCodeLabs     bool     `json:"includeCodeLabs"`
	FeedbackMode        string   `json:"feedbackMode"`
}

type TechnicalEnvironmentResponse struct {
	OperatingSystem   *string                      `json:"operatingSystem"`
	Architecture      *string                      `json:"architecture"`
	RuntimeVersions   []RuntimeRequirementResponse `json:"runtimeVersions"`
	Tools             []string                     `json:"tools"`
	CloudProvider     *string                      `json:"cloudProvider"`
	Database          *string                      `json:"database"`
	ExecutionMode     *string                      `json:"executionMode"`
	CanInstallTools   bool                         `json:"canInstallTools"`
	HasInternetAccess bool                         `json:"hasInternetAccess"`
}

type RuntimeRequirementResponse struct {
	Name    string  `json:"name"`
	Version *string `json:"version"`
}

type AssessmentDefinitionResponse struct {
	Methods                 []string                     `json:"methods"`
	SuccessCriteria         []string                     `json:"successCriteria"`
	PassingCriteria         []string                     `json:"passingCriteria"`
	FinalAssessmentRequired bool                         `json:"finalAssessmentRequired"`
	Certification           *CertificationTargetResponse `json:"certification"`
}

type CertificationTargetResponse struct {
	Name         string  `json:"name"`
	Version      *string `json:"version"`
	ReferenceURL *string `json:"referenceUrl"`
}

type FinalProjectBriefResponse struct {
	Title          string   `json:"title"`
	Description    string   `json:"description"`
	Deliverables   []string `json:"deliverables"`
	Constraints    []string `json:"constraints"`
	RequiredSkills []string `json:"requiredSkills"`
}

type CourseConstraintsResponse struct {
	AllowedTools        []string `json:"allowedTools"`
	ForbiddenTools      []string `json:"forbiddenTools"`
	AccessibilityNeeds  []string `json:"accessibilityNeeds"`
	SecurityConstraints []string `json:"securityConstraints"`
	ProductionContext   bool     `json:"productionContext"`
	PrivacyConstraints  []string `json:"privacyConstraints"`
	Other               []string `json:"other"`
}

type FreshnessRequirementsResponse struct {
	RequiresCurrentInformation bool       `json:"requiresCurrentInformation"`
	ReferenceDate              *time.Time `json:"referenceDate"`
	OfficialSourcesOnly        bool       `json:"officialSourcesOnly"`
	TargetRelease              *string    `json:"targetRelease"`
}

type BriefResolutionResponse struct {
	ConfirmedByUser bool                         `json:"confirmedByUser"`
	NeedsDiagnostic bool                         `json:"needsDiagnostic"`
	Assumptions     []BriefAssumptionResponse    `json:"assumptions"`
	Conflicts       []BriefConflictResponse      `json:"conflicts"`
	Evidence        []BriefFieldEvidenceResponse `json:"evidence"`
}

type BriefFieldEvidenceResponse struct {
	FieldPath  string    `json:"fieldPath"`
	Source     string    `json:"source"`
	Confidence string    `json:"confidence"`
	Confirmed  bool      `json:"confirmed"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

func targetBriefResponse(brief *domain.TargetBrief) *TargetBriefResponse {
	if brief == nil {
		return nil
	}
	response := targetBriefResponseValue(*brief)
	return &response
}

func targetBriefResponseValue(brief domain.TargetBrief) TargetBriefResponse {
	return TargetBriefResponse{
		Version: brief.Version, ConfirmedAt: brief.ConfirmedAt, Title: brief.Title, Synopsis: brief.Synopsis,
		Subject: brief.Subject, CurrentLevel: string(brief.CurrentLevel), TargetLevel: string(brief.TargetLevel),
		Goals: stringsResponse(brief.Goals), PrimaryGoal: brief.PrimaryGoal,
		SecondaryGoals: stringsResponse(brief.SecondaryGoals), Language: string(brief.Language),
		TargetAudience: brief.TargetAudience, TargetRole: brief.TargetRole,
		ProfessionalContext: brief.ProfessionalContext, UseCase: brief.UseCase,
		PriorExperience: stringsResponse(brief.PriorExperience), Prerequisites: stringsResponse(brief.Prerequisites),
		Scope: scopeDefinitionResponse(brief.Scope), Schedule: scheduleConstraintsResponse(brief.Schedule),
		Pedagogy: pedagogyPreferencesResponse(brief.Pedagogy), Environment: technicalEnvironmentResponse(brief.Environment),
		Assessment: assessmentDefinitionResponse(brief.Assessment), FinalProject: finalProjectBriefResponse(brief.FinalProject),
		Constraints: courseConstraintsResponse(brief.Constraints), Freshness: freshnessRequirementsResponse(brief.Freshness),
		Resolution: briefResolutionResponse(brief.Resolution),
	}
}

func scopeDefinitionResponse(scope domain.ScopeDefinition) ScopeDefinitionResponse {
	technologies := make([]TechnologyRequirementResponse, 0, len(scope.RequiredTechnologies))
	for _, technology := range scope.RequiredTechnologies {
		technologies = append(technologies, TechnologyRequirementResponse{Name: technology.Name, Version: technology.Version, Usage: technology.Usage})
	}
	return ScopeDefinitionResponse{
		IncludedTopics: stringsResponse(scope.IncludedTopics), ExcludedTopics: stringsResponse(scope.ExcludedTopics),
		RequiredTechnologies: technologies, ForbiddenTechnologies: stringsResponse(scope.ForbiddenTechnologies), Depth: string(scope.Depth),
	}
}

func scheduleConstraintsResponse(schedule domain.ScheduleConstraints) ScheduleConstraintsResponse {
	return ScheduleConstraintsResponse{
		Mode: string(schedule.Mode), WeeklyAvailabilityMinutes: schedule.WeeklyAvailabilityMinutes,
		SessionDurationMinutes: schedule.SessionDurationMinutes, Deadline: schedule.Deadline, Pace: string(schedule.Pace),
	}
}

func pedagogyPreferencesResponse(pedagogy domain.PedagogyPreferences) PedagogyPreferencesResponse {
	modes := make([]string, 0, len(pedagogy.LearningModes))
	for _, mode := range pedagogy.LearningModes {
		modes = append(modes, string(mode))
	}
	return PedagogyPreferencesResponse{
		Format: string(pedagogy.Format), TheoryPracticeRatio: pedagogy.TheoryPracticeRatio, LearningModes: modes,
		ProjectBased: pedagogy.ProjectBased, IncludeQuizzes: pedagogy.IncludeQuizzes,
		IncludeExercises: pedagogy.IncludeExercises, IncludeCodeLabs: pedagogy.IncludeCodeLabs,
		FeedbackMode: string(pedagogy.FeedbackMode),
	}
}

func technicalEnvironmentResponse(environment *domain.TechnicalEnvironment) *TechnicalEnvironmentResponse {
	if environment == nil {
		return nil
	}
	runtimes := make([]RuntimeRequirementResponse, 0, len(environment.RuntimeVersions))
	for _, runtime := range environment.RuntimeVersions {
		runtimes = append(runtimes, RuntimeRequirementResponse{Name: runtime.Name, Version: runtime.Version})
	}
	return &TechnicalEnvironmentResponse{
		OperatingSystem: environment.OperatingSystem, Architecture: environment.Architecture, RuntimeVersions: runtimes,
		Tools: stringsResponse(environment.Tools), CloudProvider: environment.CloudProvider, Database: environment.Database,
		ExecutionMode: environment.ExecutionMode, CanInstallTools: environment.CanInstallTools,
		HasInternetAccess: environment.HasInternetAccess,
	}
}

func assessmentDefinitionResponse(assessment domain.AssessmentDefinition) AssessmentDefinitionResponse {
	methods := make([]string, 0, len(assessment.Methods))
	for _, method := range assessment.Methods {
		methods = append(methods, string(method))
	}
	return AssessmentDefinitionResponse{
		Methods: methods, SuccessCriteria: stringsResponse(assessment.SuccessCriteria),
		PassingCriteria:         stringsResponse(assessment.PassingCriteria),
		FinalAssessmentRequired: assessment.FinalAssessmentRequired,
		Certification:           certificationTargetResponse(assessment.Certification),
	}
}

func certificationTargetResponse(certification *domain.CertificationTarget) *CertificationTargetResponse {
	if certification == nil {
		return nil
	}
	return &CertificationTargetResponse{Name: certification.Name, Version: certification.Version, ReferenceURL: certification.ReferenceURL}
}

func finalProjectBriefResponse(project *domain.FinalProjectBrief) *FinalProjectBriefResponse {
	if project == nil {
		return nil
	}
	return &FinalProjectBriefResponse{
		Title: project.Title, Description: project.Description, Deliverables: stringsResponse(project.Deliverables),
		Constraints: stringsResponse(project.Constraints), RequiredSkills: stringsResponse(project.RequiredSkills),
	}
}

func courseConstraintsResponse(constraints domain.CourseConstraints) CourseConstraintsResponse {
	return CourseConstraintsResponse{
		AllowedTools: stringsResponse(constraints.AllowedTools), ForbiddenTools: stringsResponse(constraints.ForbiddenTools),
		AccessibilityNeeds:  stringsResponse(constraints.AccessibilityNeeds),
		SecurityConstraints: stringsResponse(constraints.SecurityConstraints), ProductionContext: constraints.ProductionContext,
		PrivacyConstraints: stringsResponse(constraints.PrivacyConstraints), Other: stringsResponse(constraints.Other),
	}
}

func freshnessRequirementsResponse(freshness domain.FreshnessRequirements) FreshnessRequirementsResponse {
	return FreshnessRequirementsResponse{
		RequiresCurrentInformation: freshness.RequiresCurrentInformation, ReferenceDate: freshness.ReferenceDate,
		OfficialSourcesOnly: freshness.OfficialSourcesOnly, TargetRelease: freshness.TargetRelease,
	}
}

func briefResolutionResponse(resolution domain.BriefResolution) BriefResolutionResponse {
	assumptions := make([]BriefAssumptionResponse, 0, len(resolution.Assumptions))
	for _, assumption := range resolution.Assumptions {
		assumptions = append(assumptions, BriefAssumptionResponse{
			Field: string(assumption.Field), Value: assumption.Value, Reason: assumption.Reason,
			AcceptedByUser: assumption.AcceptedByUser,
		})
	}
	conflicts := make([]BriefConflictResponse, 0, len(resolution.Conflicts))
	for _, conflict := range resolution.Conflicts {
		fields := make([]string, 0, len(conflict.Fields))
		for _, field := range conflict.Fields {
			fields = append(fields, string(field))
		}
		conflicts = append(conflicts, BriefConflictResponse{Fields: fields, Message: conflict.Message, Resolved: conflict.Resolved})
	}
	evidence := make([]BriefFieldEvidenceResponse, 0, len(resolution.Evidence))
	for _, item := range resolution.Evidence {
		evidence = append(evidence, BriefFieldEvidenceResponse{
			FieldPath: string(item.FieldPath), Source: string(item.Source), Confidence: string(item.Confidence),
			Confirmed: item.Confirmed, UpdatedAt: item.UpdatedAt,
		})
	}
	return BriefResolutionResponse{
		ConfirmedByUser: resolution.ConfirmedByUser, NeedsDiagnostic: resolution.NeedsDiagnostic,
		Assumptions: assumptions, Conflicts: conflicts, Evidence: evidence,
	}
}

func stringsResponse(values []string) []string {
	if len(values) == 0 {
		return []string{}
	}
	return append([]string(nil), values...)
}
