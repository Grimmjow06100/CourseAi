package brief

import (
	"fmt"
	"slices"
	"time"
)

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

func (s ScheduleConstraints) Validate() error {
	if err := s.Mode.Validate(); err != nil {
		return err
	}
	if s.WeeklyAvailabilityMinutes < 0 || s.SessionDurationMinutes < 0 {
		return fmt.Errorf("%w: schedule duration", ErrInvalidTargetBrief)
	}
	if s.Mode == ScheduleModeDeadline && s.Deadline == nil {
		return fmt.Errorf("%w: deadline", ErrInvalidTargetBrief)
	}
	if s.WeeklyAvailabilityMinutes > 0 && s.SessionDurationMinutes > s.WeeklyAvailabilityMinutes {
		return fmt.Errorf("%w: session exceeds weekly availability", ErrInvalidTargetBrief)
	}
	if s.Pace != "" {
		return s.Pace.Validate()
	}
	return nil
}
