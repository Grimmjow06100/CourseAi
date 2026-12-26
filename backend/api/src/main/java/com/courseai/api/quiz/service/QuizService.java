package com.courseai.api.quiz.service;

import com.courseai.api.quiz.repository.QuizRepository;

import java.util.ArrayList;
import java.util.Collections;
import java.util.List;
import java.util.Map;
import java.util.UUID;
import java.util.function.Function;
import java.util.stream.Collectors;

import com.courseai.api.common.http.ApiException;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import static com.courseai.api.quiz.model.QuizModels.*;

@Service
@Transactional(readOnly = true)
public class QuizService {

    private final QuizRepository repository;

    QuizService(QuizRepository repository) {
        this.repository = repository;
    }

    /** Returns the questions without their answers. The order of the options changes with each read. */
    public QuizView quiz(String owner, UUID id) {
        var quiz = requireUnlocked(owner, id);
        var questions = quiz.questions().stream().map(question -> new QuestionView(question.order(), question.type(),
                question.question(), presented(question))).toList();
        return new QuizView(quiz.id(), quiz.courseId(), quiz.moduleId(), quiz.lessonId(), quiz.scope(), quiz.title(),
                quiz.objective(), QuizCorrection.PASSING_SCORE_PERCENT, quiz.passed(), questions);
    }

    /** Corrects and records an attempt. Attempts are unlimited and a passed quiz stays passed. */
    @Transactional
    public AttemptResult attempt(String owner, UUID id, Submission submission) {
        var quiz = requireUnlocked(owner, id);
        var lessons = quiz.scope() == Scope.lesson ? Map.<UUID, LessonRef>of()
                : repository.lessons(quiz.courseId()).stream().collect(Collectors.toMap(LessonRef::id, Function.identity()));
        var correction = QuizCorrection.of(quiz, submission, lessons);
        var saved = repository.saveAttempt(owner, id, submission.answers(), correction.scorePercent(), correction.passed());
        return new AttemptResult(saved.id(), id, correction.scorePercent(), QuizCorrection.PASSING_SCORE_PERCENT,
                correction.passed(), correction.correctCount(), correction.questions(), saved.createdAt());
    }

    private Quiz requireUnlocked(String owner, UUID id) {
        var quiz = repository.quiz(owner, id).orElseThrow(() -> ApiException.notFound("quiz"));
        if (!quiz.unlocked()) {
            throw ApiException.conflict("quiz_locked", "the previous quizzes must be passed first");
        }
        return quiz;
    }

    private static List<Option> presented(Question question) {
        if (question.type() == QuestionType.true_false) {
            return question.options();
        }
        var options = new ArrayList<>(question.options());
        Collections.shuffle(options);
        return options;
    }
}
