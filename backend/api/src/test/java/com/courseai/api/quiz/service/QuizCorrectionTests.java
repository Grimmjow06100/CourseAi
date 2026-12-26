package com.courseai.api.quiz.service;

import com.courseai.api.common.http.ApiException;

import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.UUID;
import java.util.stream.IntStream;

import org.junit.jupiter.api.Test;

import static com.courseai.api.quiz.model.QuizModels.*;
import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

class QuizCorrectionTests {

    private static final UUID LESSON = UUID.randomUUID();

    @Test
    void eightyPercentPassesAndLessDoesNot() {
        assertThat(correct(10, 8).passed()).isTrue();
        assertThat(correct(10, 8).scorePercent()).isEqualTo(80);
        assertThat(correct(10, 7).passed()).isFalse();
        // 11 of 14 is 78.57 %: the score is rounded down and does not pass.
        assertThat(correct(14, 11).scorePercent()).isEqualTo(78);
        assertThat(correct(14, 11).passed()).isFalse();
    }

    @Test
    void aMultipleChoiceNeedsExactlyTheExpectedOptions() {
        var quiz = quiz(List.of(question(1, QuestionType.multiple_choice, List.of("a", "b"))));
        assertThat(correct(quiz, answer(1, "b", "a")).correctCount()).isEqualTo(1);
        assertThat(correct(quiz, answer(1, "a")).correctCount()).isZero();
        assertThat(correct(quiz, answer(1, "a", "b", "c")).correctCount()).isZero();
    }

    @Test
    void theResultGivesTheAnswerItsExplanationAndTheLessonToReview() {
        var result = correct(quiz(List.of(question(1, QuestionType.single_choice, List.of("a")))), answer(1, "c"))
                .questions().getFirst();
        assertThat(result.correct()).isFalse();
        assertThat(result.selectedOptionIds()).containsExactly("c");
        assertThat(result.correctOptionIds()).containsExactly("a");
        assertThat(result.explanation()).isEqualTo("Parce que");
        assertThat(result.lessonToReview()).isEqualTo(new LessonRef(LESSON, "Le terminal"));
    }

    @Test
    void incompleteOrForeignAnswersAreRefused() {
        var quiz = quiz(List.of(question(1, QuestionType.single_choice, List.of("a")),
                question(2, QuestionType.true_false, List.of("b"))));
        assertThatThrownBy(() -> correct(quiz, answer(1, "a"))).isInstanceOf(ApiException.class);
        assertThatThrownBy(() -> correct(quiz, answer(1, "a", "b"), answer(2, "b"))).isInstanceOf(ApiException.class);
        assertThatThrownBy(() -> correct(quiz, answer(1, "z"), answer(2, "b"))).isInstanceOf(ApiException.class);
        assertThatThrownBy(() -> correct(quiz, answer(1, "a"), answer(1, "a"), answer(2, "b"))).isInstanceOf(ApiException.class);
        assertThatThrownBy(() -> correct(quiz, answer(1, "a"), answer(2, "b"), answer(3, "b"))).isInstanceOf(ApiException.class);
    }

    private static QuizCorrection correct(int questions, int right) {
        var answers = new ArrayList<Answer>();
        IntStream.rangeClosed(1, questions).forEach(order -> answers.add(answer(order, order <= right ? "a" : "b")));
        return correct(quiz(IntStream.rangeClosed(1, questions)
                .mapToObj(order -> question(order, QuestionType.single_choice, List.of("a"))).toList()),
                answers.toArray(Answer[]::new));
    }

    private static QuizCorrection correct(Quiz quiz, Answer... answers) {
        return QuizCorrection.of(quiz, new Submission(List.of(answers)), Map.of(LESSON, new LessonRef(LESSON, "Le terminal")));
    }

    private static Answer answer(int order, String... options) {
        return new Answer(order, List.of(options));
    }

    private static Question question(int order, QuestionType type, List<String> answer) {
        return new Question(order, type, "Question " + order, List.of(new Option("a", "A"), new Option("b", "B"),
                new Option("c", "C")), answer, "Parce que", LESSON);
    }

    private static Quiz quiz(List<Question> questions) {
        return new Quiz(UUID.randomUUID(), UUID.randomUUID(), UUID.randomUUID(), null, Scope.module, "Quiz", "Objectif",
                questions, true, false);
    }
}
