package dto

import (
	"github.com/Grimmjow06100/course-ai/backend/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/course"
)

type LessonPlanResponse struct {
	Lessons []course.Lesson `json:"lessons"`
}

// LessonContentPromptInput is what the model reads to write one lesson. The
// catalog is written in the instructions, and PreviousErrors is only present on
// the second attempt.
type LessonContentPromptInput struct {
	Course         contract.CourseContext  `json:"course"`
	Module         course.Module           `json:"module"`
	OtherLessons   []contract.OutlineEntry `json:"otherLessons"`
	Lesson         course.Lesson           `json:"lesson"`
	QuestionRange  course.QuestionRange    `json:"questionRange"`
	PreviousErrors []string                `json:"previousErrors,omitempty"`
}

func LessonContentPromptInputFrom(input contract.LessonContentInput, previousErrors []string) LessonContentPromptInput {
	others := make([]contract.OutlineEntry, 0, len(input.Lessons))
	for _, lesson := range input.Lessons {
		if lesson.Order != input.Lesson.Order {
			others = append(others, lesson)
		}
	}
	return LessonContentPromptInput{Course: input.Course, Module: input.Module, OtherLessons: others,
		Lesson: input.Lesson, QuestionRange: input.QuestionRange, PreviousErrors: previousErrors}
}

type LessonContentResponse struct {
	ContentMDX       string             `json:"contentMdx"`
	EstimatedMinutes int                `json:"estimatedMinutes"`
	KeyTakeaways     []string           `json:"keyTakeaways"`
	Quiz             lessonQuizResponse `json:"quiz"`
}

type lessonQuizResponse struct {
	Questions []quizQuestionResponse `json:"questions"`
}

type quizQuestionResponse struct {
	Type        course.QuizQuestionType `json:"type"`
	Question    string                  `json:"question"`
	Options     []course.QuizOption     `json:"options"`
	Answer      []string                `json:"answer"`
	Explanation string                  `json:"explanation"`
}

func (r lessonQuizResponse) ToDomain() course.Quiz {
	quiz := course.Quiz{Questions: make([]course.QuizQuestion, 0, len(r.Questions))}
	for index, question := range r.Questions {
		quiz.Questions = append(quiz.Questions, question.toDomain(index+1))
	}
	return quiz
}

// toDomain numbers the question from its position in the response.
func (q quizQuestionResponse) toDomain(order int) course.QuizQuestion {
	return course.QuizQuestion{Order: order, Type: q.Type, Question: q.Question, Options: q.Options,
		Answer: q.Answer, Explanation: q.Explanation}
}
