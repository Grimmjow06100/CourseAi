package course

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func validQuestion() QuizQuestion {
	return QuizQuestion{Order: 1, Type: QuizQuestionTypeSingleChoice, Question: "Quelle commande affiche le répertoire courant ?",
		Options: []QuizOption{{ID: "a", Text: "pwd"}, {ID: "b", Text: "ls"}, {ID: "c", Text: "cd"}},
		Answer:  []string{"a"}, Explanation: "pwd affiche le chemin absolu."}
}

func TestQuizQuestionValidation(t *testing.T) {
	if err := validQuestion().Validate(); err != nil {
		t.Fatalf("valid question rejected: %v", err)
	}
	for name, change := range map[string]func(*QuizQuestion){
		"unknown type":         func(q *QuizQuestion) { q.Type = "short_answer" },
		"blank explanation":    func(q *QuizQuestion) { q.Explanation = " " },
		"one option":           func(q *QuizQuestion) { q.Options = q.Options[:1] },
		"true false options":   func(q *QuizQuestion) { q.Type = QuizQuestionTypeTrueFalse },
		"duplicate option id":  func(q *QuizQuestion) { q.Options[1].ID = "a" },
		"duplicate text":       func(q *QuizQuestion) { q.Options[1].Text = "PWD" },
		"answer not an option": func(q *QuizQuestion) { q.Answer = []string{"pwd"} },
		"two answers":          func(q *QuizQuestion) { q.Answer = []string{"a", "b"} },
		"no answer": func(q *QuizQuestion) {
			q.Type, q.Answer = QuizQuestionTypeMultipleChoice, nil
		},
		"duplicate answers": func(q *QuizQuestion) {
			q.Type, q.Answer = QuizQuestionTypeMultipleChoice, []string{"a", "a"}
		},
	} {
		t.Run(name, func(t *testing.T) {
			question := validQuestion()
			change(&question)
			if err := question.Validate(); !errors.Is(err, ErrInvalidQuiz) {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func TestQuizCountOrderAndRepetition(t *testing.T) {
	quiz := Quiz{Questions: []QuizQuestion{validQuestion(), validQuestion()}}
	quiz.Questions[1].Order, quiz.Questions[1].Question = 2, "Que fait ls ?"
	if err := quiz.Validate(QuestionRange{Min: 2, Max: 3}); err != nil {
		t.Fatalf("valid quiz rejected: %v", err)
	}
	if err := quiz.Validate(QuestionRange{Min: 3, Max: 5}); !errors.Is(err, ErrInvalidQuiz) {
		t.Fatalf("short quiz error = %v", err)
	}
	quiz.Questions[1].Question = quiz.Questions[0].Question
	if err := quiz.Validate(QuestionRange{Min: 2, Max: 3}); !errors.Is(err, ErrInvalidQuiz) {
		t.Fatalf("repeated question error = %v", err)
	}
}

func TestLessonMustNotGiveTheQuiz(t *testing.T) {
	quiz := Quiz{Questions: []QuizQuestion{validQuestion()}}
	if err := quiz.ValidateNotIn("Utilise `pwd` pour te repérer."); err != nil {
		t.Fatalf("a lesson may teach the answer: %v", err)
	}
	if err := quiz.ValidateNotIn("Note : pwd  affiche le chemin\nabsolu."); !errors.Is(err, ErrInvalidQuiz) {
		t.Fatalf("explanation in the lesson error = %v", err)
	}
}

func TestQuizSourcesAreKnownAndSpread(t *testing.T) {
	first, second, unknown := uuid.New(), uuid.New(), uuid.New()
	quiz := func(sources ...*uuid.UUID) Quiz {
		result := Quiz{}
		for index, source := range sources {
			result.Questions = append(result.Questions, QuizQuestion{Order: index + 1, SourceLessonID: source})
		}
		return result
	}
	groups := [][]uuid.UUID{{first}, {second}}
	if err := quiz(&first, &second, &second).ValidateSources(groups); err != nil {
		t.Fatalf("spread quiz rejected: %v", err)
	}
	for name, candidate := range map[string]Quiz{
		"missing source": quiz(&first, nil), "unknown source": quiz(&first, &unknown), "one lesson only": quiz(&first, &first),
	} {
		if err := candidate.ValidateSources(groups); !errors.Is(err, ErrInvalidQuiz) {
			t.Errorf("%s error = %v", name, err)
		}
	}
}

func TestLessonMetadataBounds(t *testing.T) {
	takeaways := []string{"Un", "Deux", "Trois"}
	if err := ValidateLessonMetadata(10, takeaways); err != nil {
		t.Fatal(err)
	}
	for _, minutes := range []int{4, 46} {
		if err := ValidateLessonMetadata(minutes, takeaways); !errors.Is(err, ErrInvalidLesson) {
			t.Errorf("%d minutes error = %v", minutes, err)
		}
	}
	if err := ValidateLessonMetadata(10, takeaways[:2]); !errors.Is(err, ErrInvalidLesson) {
		t.Errorf("two takeaways error = %v", err)
	}
}
