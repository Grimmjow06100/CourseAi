package dto

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/Grimmjow06100/course-ai/backend/internal/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/domain/course"
)

// QuizPromptInput names each lesson by a short reference: a model copies "M1L2"
// more reliably than a UUID, and the schema lists the accepted references.
type QuizPromptInput struct {
	Course        contract.CourseContext `json:"course"`
	Modules       []quizPromptModule     `json:"modules"`
	QuestionRange course.QuestionRange   `json:"questionRange"`

	lessons map[string]uuid.UUID
	groups  [][]uuid.UUID
	refs    []string
}

type quizPromptModule struct {
	Title   string             `json:"title"`
	Lessons []quizPromptLesson `json:"lessons"`
}

type quizPromptLesson struct {
	Ref          string   `json:"ref"`
	Title        string   `json:"title"`
	LearningGoal string   `json:"learningGoal"`
	KeyTakeaways []string `json:"keyTakeaways"`
}

func QuizPromptInputFrom(input contract.QuizInput) QuizPromptInput {
	result := QuizPromptInput{Course: input.Course, QuestionRange: input.QuestionRange, lessons: map[string]uuid.UUID{}}
	for _, module := range input.Modules {
		prompt := quizPromptModule{Title: module.Title}
		group := make([]uuid.UUID, 0, len(module.Lessons))
		for _, lesson := range module.Lessons {
			ref := fmt.Sprintf("M%dL%d", module.Order, lesson.Order)
			prompt.Lessons = append(prompt.Lessons, quizPromptLesson{Ref: ref, Title: lesson.Title,
				LearningGoal: lesson.LearningGoal, KeyTakeaways: lesson.KeyTakeaways})
			result.lessons[ref] = lesson.ID
			result.refs = append(result.refs, ref)
			group = append(group, lesson.ID)
		}
		result.Modules = append(result.Modules, prompt)
		result.groups = append(result.groups, group)
	}
	return result
}

// Refs returns the references accepted in the response, in course order.
func (i QuizPromptInput) Refs() []string { return i.refs }

// Groups returns the parts that the questions must cover: the lessons of a
// single module, otherwise the modules.
func (i QuizPromptInput) Groups() [][]uuid.UUID {
	if len(i.groups) != 1 {
		return i.groups
	}
	lessons := make([][]uuid.UUID, 0, len(i.groups[0]))
	for _, lesson := range i.groups[0] {
		lessons = append(lessons, []uuid.UUID{lesson})
	}
	return lessons
}

type QuizResponse struct {
	Questions []sourcedQuestionResponse `json:"questions"`
}

type sourcedQuestionResponse struct {
	SourceLesson string                  `json:"sourceLesson"`
	Type         course.QuizQuestionType `json:"type"`
	Question     string                  `json:"question"`
	Options      []course.QuizOption     `json:"options"`
	Answer       []string                `json:"answer"`
	Explanation  string                  `json:"explanation"`
}

// ToDomain resolves the references. An unknown one gives no source lesson, which
// course.Quiz.ValidateSources refuses.
func (r QuizResponse) ToDomain(input QuizPromptInput) course.Quiz {
	quiz := course.Quiz{Questions: make([]course.QuizQuestion, 0, len(r.Questions))}
	for index, response := range r.Questions {
		question := quizQuestionResponse{Type: response.Type, Question: response.Question, Options: response.Options,
			Answer: response.Answer, Explanation: response.Explanation}.toDomain(index + 1)
		if lesson, known := input.lessons[response.SourceLesson]; known {
			question.SourceLessonID = &lesson
		}
		quiz.Questions = append(quiz.Questions, question)
	}
	return quiz
}
