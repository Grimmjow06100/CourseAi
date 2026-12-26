package com.courseai.api.quiz.repository;

import java.time.Instant;
import java.util.List;
import java.util.Optional;
import java.util.UUID;

import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Repository;
import tools.jackson.core.type.TypeReference;
import tools.jackson.databind.json.JsonMapper;

import static com.courseai.api.common.jdbc.Rows.*;
import static com.courseai.api.quiz.model.QuizModels.*;

@Repository
public class QuizRepository {

    private static final TypeReference<List<Question>> QUESTIONS = new TypeReference<>() {};

    private final JdbcClient jdbc;
    private final JsonMapper json;

    QuizRepository(JdbcClient jdbc, JsonMapper json) {
        this.jdbc = jdbc;
        this.json = json;
    }

    public record SavedAttempt(UUID id, Instant createdAt) {}

    public Optional<Quiz> quiz(String owner, UUID id) {
        return jdbc.sql("""
                select q.id, q.course_id, q.module_id, q.lesson_id, q.scope, q.title, q.objective, q.questions,
                    s.unlocked, s.passed
                from quizzes q join quiz_states s on s.quiz_id = q.id join courses c on c.id = q.course_id
                where q.id = :id and c.owner_id = :owner
                """).param("id", id).param("owner", owner).query((r, n) -> new Quiz(uuid(r, "id"),
                        uuid(r, "course_id"), uuid(r, "module_id"), uuid(r, "lesson_id"),
                        Scope.valueOf(r.getString("scope")), r.getString("title"), r.getString("objective"),
                        json.readValue(r.getString("questions"), QUESTIONS), r.getBoolean("unlocked"),
                        r.getBoolean("passed"))).optional();
    }

    public List<LessonRef> lessons(UUID course) {
        return jdbc.sql("select l.id, l.title from lessons l join modules m on m.id = l.module_id where m.course_id = :id")
                .param("id", course).query((r, n) -> new LessonRef(uuid(r, "id"), r.getString("title"))).list();
    }

    public SavedAttempt saveAttempt(String owner, UUID quiz, List<Answer> answers, int score, boolean passed) {
        return jdbc.sql("""
                insert into quiz_attempts(quiz_id, owner_id, answers, score_percent, passed)
                values (:quiz, :owner, cast(:answers as jsonb), :score, :passed) returning id, created_at
                """).param("quiz", quiz).param("owner", owner).param("answers", json.writeValueAsString(answers))
                .param("score", score).param("passed", passed)
                .query((r, n) -> new SavedAttempt(uuid(r, "id"), instant(r, "created_at"))).single();
    }
}
