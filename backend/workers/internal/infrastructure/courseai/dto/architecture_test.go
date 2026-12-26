package dto

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/Grimmjow06100/course-ai/backend/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/brief"
)

func TestArchitectureKeepsTheLevelsOfTheBrief(t *testing.T) {
	requestID := uuid.New()
	response := ArchitectureResponse{Title: "Linux", Synopsis: "Course", TargetAudience: " Developers ",
		Modules: []architectureModule{{Order: 1, Title: "Basics", Description: "Commands", KeyLearningPoints: []string{"shell"}}}}
	input := contract.ArchitectureInput{RequestID: requestID,
		Brief: brief.TargetBrief{Language: brief.CourseLanguageEN, CurrentLevel: brief.LevelBeginner, TargetLevel: brief.LevelExpert}}
	course, err := response.ToDomain(input)
	if err != nil {
		t.Fatalf("ToDomain() error = %v", err)
	}
	if course.RequestID != requestID || course.Language != "en" || course.CurrentLevel != "beginner" || course.TargetLevel != "expert" ||
		len(course.Modules) != 1 || course.Modules[0].Order != 1 || *course.TargetAudience != "Developers" {
		t.Fatalf("unexpected mapped course: %+v", course)
	}
	response.Modules[0].Order = 2
	if _, err := response.ToDomain(input); !errors.Is(err, domain.ErrInvalidOrder) {
		t.Fatalf("module order error = %v", err)
	}
	response.Modules = nil
	if _, err := response.ToDomain(input); !errors.Is(err, domain.ErrInvalidCollection) {
		t.Fatalf("missing modules error = %v", err)
	}
}
