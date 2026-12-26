package com.courseai.api.quiz.model;

import java.time.Instant;
import java.util.List;
import java.util.UUID;

import jakarta.validation.Valid;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotEmpty;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Positive;
import jakarta.validation.constraints.Size;

public final class QuizModels {

    private QuizModels() {}

    /** Constant names are the wire and database values. */
    public enum Scope { lesson, module, course }

    public enum QuestionType { single_choice, multiple_choice, true_false }

    /** Stored quiz with its answers. It never leaves the server in this form. */
    public record Quiz(UUID id, UUID courseId, UUID moduleId, UUID lessonId, Scope scope, String title, String objective,
                List<Question> questions, boolean unlocked, boolean passed) {}

    public record Question(int order, QuestionType type, String question, List<Option> options, List<String> answer,
                    String explanation, UUID sourceLessonId) {}

    public record Option(String id, String text) {}

    /** What the learner sees before answering. */
    public record QuizView(UUID id, UUID courseId, UUID moduleId, UUID lessonId, Scope scope, String title, String objective,
                    int passingScorePercent, boolean passed, List<QuestionView> questions) {}

    public record QuestionView(int order, QuestionType type, String question, List<Option> options) {}

    public record Submission(@NotEmpty @Size(max = 100) List<@NotNull @Valid Answer> answers) {}

    public record Answer(@Positive int questionOrder,
                  @NotEmpty @Size(max = 20) List<@NotBlank @Size(max = 100) String> selectedOptionIds) {}

    public record AttemptResult(UUID id, UUID quizId, int scorePercent, int passingScorePercent, boolean passed,
                         int correctCount, List<QuestionResult> questions, Instant createdAt) {}

    /** {@code lessonToReview} is only set for a module quiz or the final quiz. */
    public record QuestionResult(int order, boolean correct, List<String> selectedOptionIds, List<String> correctOptionIds,
                          String explanation, LessonRef lessonToReview) {}

    public record LessonRef(UUID id, String title) {}
}
