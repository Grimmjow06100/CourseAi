package com.courseai.api.quiz.controller;

import com.courseai.api.quiz.service.QuizService;

import java.security.Principal;
import java.util.UUID;

import jakarta.validation.Valid;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import static com.courseai.api.quiz.model.QuizModels.*;

@RestController
@RequestMapping("/api/quizzes")
class QuizController {

    private final QuizService quizzes;

    QuizController(QuizService quizzes) {
        this.quizzes = quizzes;
    }

    @GetMapping("/{id}")
    QuizView quiz(Principal user, @PathVariable UUID id) {
        return quizzes.quiz(user.getName(), id);
    }

    @PostMapping("/{id}/attempts")
    AttemptResult attempt(Principal user, @PathVariable UUID id, @Valid @RequestBody Submission submission) {
        return quizzes.attempt(user.getName(), id, submission);
    }
}
