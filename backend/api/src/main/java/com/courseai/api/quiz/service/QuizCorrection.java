package com.courseai.api.quiz.service;

import java.util.HashMap;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.UUID;

import com.courseai.api.common.http.ApiException;

import static com.courseai.api.quiz.model.QuizModels.*;

/** Corrects one submission. A question is right when exactly the expected options are selected. */
record QuizCorrection(int scorePercent, boolean passed, int correctCount, List<QuestionResult> questions) {

    /** Share of right answers that validates any quiz. A rule of the product, not a setting of a course. */
    static final int PASSING_SCORE_PERCENT = 80;

    static QuizCorrection of(Quiz quiz, Submission submission, Map<UUID, LessonRef> lessons) {
        var answers = new HashMap<Integer, List<String>>();
        for (var answer : submission.answers()) {
            if (answers.putIfAbsent(answer.questionOrder(), answer.selectedOptionIds()) != null) {
                throw ApiException.badRequest("duplicate quiz answer");
            }
        }
        var results = quiz.questions().stream()
                .map(question -> correct(question, answers.remove(question.order()), lessons)).toList();
        if (!answers.isEmpty()) {
            throw ApiException.badRequest("unknown quiz question");
        }
        int correct = (int) results.stream().filter(QuestionResult::correct).count();
        // Rounded down, so that a displayed score of 80 always passes.
        int score = correct * 100 / results.size();
        return new QuizCorrection(score, score >= PASSING_SCORE_PERCENT, correct, results);
    }

    private static QuestionResult correct(Question question, List<String> selected, Map<UUID, LessonRef> lessons) {
        if (selected == null) {
            throw ApiException.badRequest("missing quiz answer");
        }
        var chosen = new HashSet<>(selected);
        var known = question.options().stream().map(Option::id).toList();
        if (chosen.size() != selected.size() || !known.containsAll(chosen)
                || question.type() != QuestionType.multiple_choice && chosen.size() != 1) {
            throw ApiException.badRequest("invalid quiz answer");
        }
        return new QuestionResult(question.order(), chosen.equals(new HashSet<>(question.answer())), selected,
                question.answer(), question.explanation(),
                question.sourceLessonId() == null ? null : lessons.get(question.sourceLessonId()));
    }
}
