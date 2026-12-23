package course

import (
	"errors"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/domain"
	"github.com/google/uuid"
)

func TestQuizRejectsQuestionTypeMismatchWhenQuizIsNotMixed(t *testing.T) {
	answer := "B"
	_, err := NewQuizAt(NewQuizParams{
		LessonID:   uuid.New(),
		Type:       QuizTypeSingleChoice,
		Difficulty: DifficultyBeginner,
		Title:      "Docker quiz",
		Objective:  "Validate Docker basics",
		Questions: []QuizQuestion{
			{
				Order:    1,
				Type:     QuizQuestionTypeMultipleChoice,
				Question: "Select valid Docker commands.",
				Options: []QuizOption{
					{Order: 1, Text: "A"},
					{Order: 2, Text: "B"},
				},
				Answer:     QuizAnswer{Answer: &answer},
				Correction: "Docker has several commands.",
			},
		},
	}, time.Unix(0, 0))

	if !errors.Is(err, ErrInvalidQuizAnswer) && !errors.Is(err, ErrInvalidQuizQuestionType) {
		t.Fatalf("expected quiz validation error, got: %v", err)
	}
}

func TestMixedQuizAcceptsDifferentQuestionTypes(t *testing.T) {
	singleAnswer := "docker ps"
	multipleAnswers := []string{"FROM", "RUN"}

	quiz, err := NewQuizAt(NewQuizParams{
		LessonID:   uuid.New(),
		Type:       QuizTypeMixed,
		Difficulty: DifficultyIntermediate,
		Title:      "Docker mixed quiz",
		Objective:  "Validate Docker knowledge",
		Questions: []QuizQuestion{
			{
				Order:    1,
				Type:     QuizQuestionTypeSingleChoice,
				Question: "Which command lists running containers?",
				Options: []QuizOption{
					{Order: 1, Text: "docker images"},
					{Order: 2, Text: "docker ps"},
				},
				Answer:     QuizAnswer{Answer: &singleAnswer},
				Correction: "`docker ps` lists running containers.",
			},
			{
				Order:    2,
				Type:     QuizQuestionTypeMultipleChoice,
				Question: "Which Dockerfile instructions are valid?",
				Options: []QuizOption{
					{Order: 1, Text: "FROM"},
					{Order: 2, Text: "RUN"},
					{Order: 3, Text: "DOCKER_LOGIN"},
				},
				Answer:     QuizAnswer{Answers: multipleAnswers},
				Correction: "`FROM` and `RUN` are valid Dockerfile instructions.",
			},
		},
	}, time.Unix(0, 0))
	if err != nil {
		t.Fatalf("expected mixed quiz to be valid, got: %v", err)
	}

	if len(quiz.Questions) != 2 {
		t.Fatalf("expected 2 questions, got %d", len(quiz.Questions))
	}
}

func TestQuizRejectsOptionCountsThatAreTooLow(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		quizType  QuizType
		question  QuizQuestion
		wantError error
	}{
		{
			name:     "single choice requires at least two options",
			quizType: QuizTypeSingleChoice,
			question: QuizQuestion{
				Order:    1,
				Type:     QuizQuestionTypeSingleChoice,
				Question: "Quelle commande liste les fichiers ?",
				Options: []QuizOption{
					{Order: 1, Text: "ls"},
				},
				Answer:     QuizAnswer{Answer: new("ls")},
				Correction: "`ls` liste les fichiers.",
			},
			wantError: domain.ErrInvalidCollection,
		},
		{
			name:     "multiple choice requires at least three options",
			quizType: QuizTypeMultipleChoice,
			question: QuizQuestion{
				Order:    1,
				Type:     QuizQuestionTypeMultipleChoice,
				Question: "Quelles commandes affichent des informations ?",
				Options: []QuizOption{
					{Order: 1, Text: "pwd"},
					{Order: 2, Text: "ls"},
				},
				Answer:     QuizAnswer{Answers: []string{"pwd", "ls"}},
				Correction: "`pwd` et `ls` affichent des informations utiles.",
			},
			wantError: domain.ErrInvalidCollection,
		},
		{
			name:     "true false requires exactly two options",
			quizType: QuizTypeTrueFalse,
			question: QuizQuestion{
				Order:    1,
				Type:     QuizQuestionTypeTrueFalse,
				Question: "Linux est un noyau.",
				Options: []QuizOption{
					{Order: 1, Text: "Vrai"},
					{Order: 2, Text: "Faux"},
					{Order: 3, Text: "Cela depend"},
				},
				Answer:     QuizAnswer{Answer: new("Vrai")},
				Correction: "Linux designe le noyau du systeme.",
			},
			wantError: domain.ErrInvalidCollection,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := NewQuizAt(NewQuizParams{
				LessonID:   uuid.New(),
				Type:       tc.quizType,
				Difficulty: DifficultyBeginner,
				Title:      "Quiz Linux",
				Objective:  "Verifier les fondamentaux Linux.",
				Questions:  []QuizQuestion{tc.question},
			}, time.Unix(0, 0))
			if !errors.Is(err, tc.wantError) {
				t.Fatalf("expected %v, got %v", tc.wantError, err)
			}
		})
	}
}

func TestQuizRejectsDuplicateMultipleChoiceAnswers(t *testing.T) {
	t.Parallel()

	_, err := NewQuizAt(NewQuizParams{
		LessonID:   uuid.New(),
		Type:       QuizTypeMultipleChoice,
		Difficulty: DifficultyBeginner,
		Title:      "Quiz Linux",
		Objective:  "Verifier les commandes Linux.",
		Questions: []QuizQuestion{
			{
				Order:    1,
				Type:     QuizQuestionTypeMultipleChoice,
				Question: "Quelles commandes affichent des informations ?",
				Options: []QuizOption{
					{Order: 1, Text: "pwd"},
					{Order: 2, Text: "ls"},
					{Order: 3, Text: "cd"},
				},
				Answer:     QuizAnswer{Answers: []string{"pwd", " PWD "}},
				Correction: "`pwd` affiche le repertoire courant.",
			},
		},
	}, time.Unix(0, 0))
	if !errors.Is(err, ErrInvalidQuizAnswer) {
		t.Fatalf("expected invalid quiz answer error, got: %v", err)
	}
}

func TestQuizRejectsNonContiguousQuestionAndOptionOrders(t *testing.T) {
	t.Parallel()

	answer := "ls"
	_, err := NewQuizAt(NewQuizParams{
		LessonID:   uuid.New(),
		Type:       QuizTypeSingleChoice,
		Difficulty: DifficultyBeginner,
		Title:      "Quiz Linux",
		Objective:  "Verifier les commandes Linux.",
		Questions: []QuizQuestion{
			{
				Order:    1,
				Type:     QuizQuestionTypeSingleChoice,
				Question: "Quelle commande liste les fichiers ?",
				Options: []QuizOption{
					{Order: 1, Text: "pwd"},
					{Order: 2, Text: "ls"},
				},
				Answer:     QuizAnswer{Answer: &answer},
				Correction: "`ls` liste les fichiers.",
			},
			{
				Order:    3,
				Type:     QuizQuestionTypeSingleChoice,
				Question: "Quelle commande affiche le dossier courant ?",
				Options: []QuizOption{
					{Order: 1, Text: "pwd"},
					{Order: 2, Text: "cd"},
				},
				Answer:     QuizAnswer{Answer: new("pwd")},
				Correction: "`pwd` affiche le dossier courant.",
			},
		},
	}, time.Unix(0, 0))
	if !errors.Is(err, domain.ErrInvalidCollection) {
		t.Fatalf("expected invalid collection for question order gap, got: %v", err)
	}

	_, err = NewQuizAt(NewQuizParams{
		LessonID:   uuid.New(),
		Type:       QuizTypeSingleChoice,
		Difficulty: DifficultyBeginner,
		Title:      "Quiz Linux",
		Objective:  "Verifier les commandes Linux.",
		Questions: []QuizQuestion{
			{
				Order:    1,
				Type:     QuizQuestionTypeSingleChoice,
				Question: "Quelle commande liste les fichiers ?",
				Options: []QuizOption{
					{Order: 1, Text: "pwd"},
					{Order: 3, Text: "ls"},
				},
				Answer:     QuizAnswer{Answer: new("ls")},
				Correction: "`ls` liste les fichiers.",
			},
		},
	}, time.Unix(0, 0))
	if !errors.Is(err, domain.ErrInvalidCollection) {
		t.Fatalf("expected invalid collection for option order gap, got: %v", err)
	}
}
