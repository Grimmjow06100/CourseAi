package domain

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type NewCourseParams struct {
	RequestID               uuid.UUID
	OwnerID                 string
	Language                CourseLanguage
	InitialUserPrompt       string
	Title                   string
	Synopsis                string
	TargetAudience          *string
	CurrentLevel            Level
	TargetLevel             Level
	Prerequisites           []string
	Goals                   []string
	AcquiredSkills          []string
	FinalProjectTitle       *string
	FinalProjectDescription *string
	FinalProjectConstraints []string
}

type Course struct {
	ID                      uuid.UUID              `json:"id"`
	RequestID               uuid.UUID              `json:"requestId"`
	OwnerID                 string                 `json:"ownerId"`
	Language                CourseLanguage         `json:"language"`
	Status                  CourseGenerationStatus `json:"status"`
	InitialUserPrompt       string                 `json:"initialUserPrompt"`
	Title                   string                 `json:"title"`
	Synopsis                string                 `json:"synopsis"`
	TargetAudience          *string                `json:"targetAudience"`
	CurrentLevel            Level                  `json:"currentLevel"`
	TargetLevel             Level                  `json:"targetLevel"`
	Prerequisites           []string               `json:"prerequisites"`
	Goals                   []string               `json:"goals"`
	AcquiredSkills          []string               `json:"acquiredSkills"`
	FinalProjectTitle       *string                `json:"finalProjectTitle"`
	FinalProjectDescription *string                `json:"finalProjectDescription"`
	FinalProjectConstraints []string               `json:"finalProjectConstraints"`
	RawArchitectureOutput   json.RawMessage        `json:"rawArchitectureOutput"`
	Modules                 []Module               `json:"modules"`
	CreatedAt               time.Time              `json:"createdAt"`
	UpdatedAt               time.Time              `json:"updatedAt"`
}

func NewCourse(params NewCourseParams) (Course, error) {
	return NewCourseAt(params, time.Now())
}

func NewCourseAt(params NewCourseParams, now time.Time) (Course, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return Course{}, fmt.Errorf("%w: %v", ErrNewUUIDCreation, err)
	}

	course := Course{
		ID:                      id,
		RequestID:               params.RequestID,
		OwnerID:                 strings.TrimSpace(params.OwnerID),
		Language:                params.Language,
		Status:                  CourseStatusLessonsGenerating,
		InitialUserPrompt:       normalizeText(params.InitialUserPrompt),
		Title:                   normalizeText(params.Title),
		Synopsis:                normalizeText(params.Synopsis),
		TargetAudience:          trimOptionalString(params.TargetAudience),
		CurrentLevel:            params.CurrentLevel,
		TargetLevel:             params.TargetLevel,
		Prerequisites:           normalizeStringSlice(params.Prerequisites),
		Goals:                   normalizeStringSlice(params.Goals),
		AcquiredSkills:          normalizeStringSlice(params.AcquiredSkills),
		FinalProjectTitle:       trimOptionalString(params.FinalProjectTitle),
		FinalProjectDescription: trimOptionalString(params.FinalProjectDescription),
		FinalProjectConstraints: normalizeStringSlice(params.FinalProjectConstraints),
		CreatedAt:               now,
		UpdatedAt:               now,
	}

	if err := course.Validate(); err != nil {
		return Course{}, err
	}
	return course, nil
}

func (c Course) Validate() error {
	return c.ValidateWithRelations()
}

func (c Course) ValidateCourseOnly() error {
	if c.ID == uuid.Nil {
		return fmt.Errorf("%w: course id", ErrBlankField)
	}
	if c.RequestID == uuid.Nil {
		return fmt.Errorf("%w: request id", ErrBlankField)
	}
	if err := validateOwnerID(c.OwnerID); err != nil {
		return fmt.Errorf("%w: course owner id", err)
	}
	if err := c.Language.Validate(); err != nil {
		return err
	}
	if err := c.Status.Validate(); err != nil {
		return err
	}
	if err := requireNotBlank("initial user prompt", c.InitialUserPrompt); err != nil {
		return err
	}
	if err := requireNotBlank("title", c.Title); err != nil {
		return err
	}
	if err := requireNotBlank("synopsis", c.Synopsis); err != nil {
		return err
	}
	if err := c.CurrentLevel.Validate(); err != nil {
		return err
	}
	if err := c.TargetLevel.Validate(); err != nil {
		return err
	}
	return nil
}

func (c Course) ValidateWithRelations() error {
	if err := c.ValidateCourseOnly(); err != nil {
		return err
	}
	if err := validateUniqueModuleOrders(c.Modules); err != nil {
		return err
	}
	for _, module := range c.Modules {
		if err := module.Validate(); err != nil {
			return err
		}
	}
	if c.Status == CourseStatusCompleted && !c.HasCompleteContent() {
		return ErrMissingCourseContent
	}
	return nil
}
func (c *Course) AddModule(module Module) error {
	if module.CourseID == uuid.Nil {
		module.CourseID = c.ID
	}
	if module.CourseID != c.ID {
		return fmt.Errorf("%w: module course id does not match course id", ErrInvalidCollection)
	}
	for _, existing := range c.Modules {
		if existing.Order == module.Order {
			return ErrDuplicateModuleOrder
		}
	}
	if err := module.Validate(); err != nil {
		return err
	}
	c.Modules = append(c.Modules, module)
	c.UpdatedAt = time.Now()
	return nil
}

func (c *Course) TransitionTo(next CourseGenerationStatus) error {
	if err := next.Validate(); err != nil {
		return err
	}
	if !c.Status.CanTransitionTo(next) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidStatusTransition, c.Status, next)
	}
	c.Status = next
	c.UpdatedAt = time.Now()
	return nil
}

func (c *Course) MarkContentGenerating() error {
	return c.TransitionTo(CourseStatusContentGenerating)
}

func (c *Course) MarkCompleted() error {
	return c.MarkCompletedWithValidatedContent(c.HasCompleteContent())
}

func (c *Course) MarkCompletedWithValidatedContent(hasCompleteContent bool) error {
	if !hasCompleteContent {
		return ErrMissingCourseContent
	}
	return c.TransitionTo(CourseStatusCompleted)
}

// ReconcileCompletedContent repairs lifecycle bookkeeping only after persisted content is validated.
func (c *Course) ReconcileCompletedContent(complete bool) error {
	if !complete {
		return ErrMissingCourseContent
	}
	c.Status = CourseStatusCompleted
	return nil
}

func (c *Course) MarkFailed() error {
	return c.TransitionTo(CourseStatusFailed)
}

func (c *Course) RestartGenerationFromFailure(next CourseGenerationStatus) error {
	if c.Status != CourseStatusFailed && c.Status != CourseStatusPartial {
		return fmt.Errorf("%w: course is not failed", ErrInvalidStatusTransition)
	}
	switch next {
	case CourseStatusLessonsGenerating, CourseStatusContentGenerating:
		c.Status = next
		c.UpdatedAt = time.Now()
		return nil
	default:
		return fmt.Errorf("%w: %s -> %s", ErrInvalidStatusTransition, c.Status, next)
	}
}

func (c Course) TotalDurationMinutes() int {
	total := 0
	for _, module := range c.Modules {
		total += module.TotalDurationMinutes()
	}
	return total
}

func (c Course) HasCompleteContent() bool {
	if len(c.Modules) == 0 {
		return false
	}
	for _, module := range c.Modules {
		if !module.HasCompleteLessons() {
			return false
		}
	}
	return true
}

func validateUniqueModuleOrders(modules []Module) error {
	seen := make(map[int]struct{}, len(modules))
	for _, module := range modules {
		if _, ok := seen[module.Order]; ok {
			return ErrDuplicateModuleOrder
		}
		seen[module.Order] = struct{}{}
	}
	return nil
}

// HasAllLessonPlans reports whether every module has a persisted lesson plan.
func (course Course) HasAllLessonPlans() bool {
	if len(course.Modules) == 0 {
		return false
	}
	for _, module := range course.Modules {
		if len(module.Lessons) == 0 {
			return false
		}
	}
	return true
}
