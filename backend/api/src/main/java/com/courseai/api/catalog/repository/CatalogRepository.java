package com.courseai.api.catalog.repository;

import java.sql.ResultSet;
import java.sql.SQLException;
import java.time.Instant;
import java.util.Collection;
import java.util.List;
import java.util.Optional;
import java.util.UUID;

import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Repository;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;
import com.courseai.api.catalog.model.CatalogModels.Module;

import static com.courseai.api.catalog.model.CatalogModels.*;
import static com.courseai.api.common.jdbc.Rows.*;

/**
 * Reads the owner's catalog. Every public method takes the owner and filters on it in SQL.
 * Column lists are explicit so that the raw model outputs stored beside the content are never read.
 */
@Repository
public class CatalogRepository {

    private static final String SUMMARY_COLUMNS = """
            c.id, c.request_id, c.language, c.status, c.title, c.synopsis, c.current_level, c.target_level,
            c.created_at, c.updated_at""";
    private static final String COURSE_COLUMNS = SUMMARY_COLUMNS + """
            , c.initial_user_prompt, c.target_audience, c.prerequisites, c.goals, c.acquired_skills,
            c.final_project_title, c.final_project_description, c.final_project_constraints""";
    private static final String MODULE_COLUMNS = """
            m.id, m.course_id, m.module_order, m.title, m.description, m.key_learning_points, m.created_at,
            m.updated_at""";
    private static final String LESSON_COLUMNS = """
            l.id, l.module_id, l.lesson_order, l.title, l.type, l.estimated_duration_minutes, l.learning_goal,
            l.requires_diagram, l.technical_keywords, l.content_markdown, l.completed_at, l.created_at,
            l.updated_at""";
    private static final String EXERCISE_COLUMNS = """
            e.id, e.lesson_id, e.type, e.difficulty, e.title, e.objective, e.instructions_markdown,
            e.content_markdown, e.payload, e.created_at, e.updated_at""";
    private static final String QUIZ_COLUMNS = """
            q.id, q.lesson_id, q.type, q.difficulty, q.title, q.objective, q.questions, q.created_at, q.updated_at""";

    private static final String COURSE_FILTER = """
            from courses c where c.owner_id = :owner
              and (:status = '' or c.status = cast(nullif(:status, '') as course_generation_status))
              and (:language = '' or c.language = cast(nullif(:language, '') as course_language))
              and (:search = '' or c.title ilike :pattern escape '!' or c.synopsis ilike :pattern escape '!')
            """;
    private static final String MODULE_OWNER = """
            from modules m join courses c on c.id = m.course_id
            where c.owner_id = :owner and
            """;
    private static final String LESSON_OWNER = """
            from lessons l join modules m on m.id = l.module_id join courses c on c.id = m.course_id
            where c.owner_id = :owner and
            """;
    private static final String ACTIVITY_OWNER = """
            join lessons l on l.id = %1$s.lesson_id join modules m on m.id = l.module_id
            join courses c on c.id = m.course_id
            where c.owner_id = :owner and %1$s.lesson_id in (:lessons)
            order by %1$s.lesson_id, %1$s.created_at, %1$s.id
            """;

    private final JdbcClient jdbc;
    private final JsonMapper json;

    CatalogRepository(JdbcClient jdbc, JsonMapper json) {
        this.jdbc = jdbc;
        this.json = json;
    }

    public List<Summary> summaries(String owner, CourseFilter filter) {
        // Column and direction come from the closed whitelist in CourseFilter.parse.
        String order = " order by c." + filter.sortColumn() + " " + filter.direction() + ", c.id desc";
        return filtered("select " + SUMMARY_COLUMNS + " " + COURSE_FILTER + order + " limit :limit offset :offset",
                owner, filter)
                .param("limit", filter.pagination().size()).param("offset", filter.pagination().offset())
                .query((row, rowNum) -> summary(row)).list();
    }

    public long count(String owner, CourseFilter filter) {
        return filtered("select count(*) " + COURSE_FILTER, owner, filter).query(Long.class).single();
    }

    private JdbcClient.StatementSpec filtered(String sql, String owner, CourseFilter filter) {
        return jdbc.sql(sql).param("owner", owner).param("status", filter.status())
                .param("language", filter.language()).param("search", filter.search())
                .param("pattern", containsPattern(filter.search()));
    }

    public Optional<Course> course(String owner, UUID id) {
        return jdbc.sql("select " + COURSE_COLUMNS + " from courses c where c.owner_id = :owner and c.id = :id")
                .param("owner", owner).param("id", id).query((r, n) -> new Course(summary(r),
                        r.getString("initial_user_prompt"), r.getString("target_audience"), json(r, "prerequisites"),
                        json(r, "goals"), json(r, "acquired_skills"), r.getString("final_project_title"),
                        r.getString("final_project_description"), json(r, "final_project_constraints"))).optional();
    }

    public boolean deleteCourse(String owner, UUID id) {
        return jdbc.sql("""
                delete from generation_requests r using courses c
                where c.request_id = r.id and c.owner_id = :owner and r.owner_id = :owner and c.id = :id
                """)
                .param("owner", owner).param("id", id).update() == 1;
    }

    public Optional<Module> module(String owner, UUID id) {
        return owned("select " + MODULE_COLUMNS + " " + MODULE_OWNER + " m.id = :id", owner, id)
                .query(this::moduleRow).optional();
    }

    public List<Module> modules(String owner, UUID course) {
        return owned("select " + MODULE_COLUMNS + " " + MODULE_OWNER + " c.id = :id order by m.module_order",
                owner, course).query(this::moduleRow).list();
    }

    public Optional<Lesson> lesson(String owner, UUID id) {
        return owned("select " + LESSON_COLUMNS + " " + LESSON_OWNER + " l.id = :id", owner, id)
                .query(this::lessonRow).optional();
    }

    public List<Lesson> lessons(String owner, UUID module) {
        return owned("select " + LESSON_COLUMNS + " " + LESSON_OWNER + " m.id = :id order by l.lesson_order",
                owner, module).query(this::lessonRow).list();
    }

    /** Every lesson of a course in reading order, in one query. */
    public List<Lesson> courseLessons(String owner, UUID course) {
        return owned("select " + LESSON_COLUMNS + " " + LESSON_OWNER
                + " c.id = :id order by m.module_order, l.lesson_order", owner, course).query(this::lessonRow).list();
    }

    public record Completion(Instant completedAt, Instant updatedAt) {}

    /** Sets the completion time once and returns the stored times, or empty when the lesson is not the owner's. */
    public Optional<Completion> markComplete(String owner, UUID lesson) {
        return jdbc.sql("""
                with owned as (
                    select l.id, l.completed_at, l.updated_at from lessons l join modules m on m.id = l.module_id
                    join courses c on c.id = m.course_id where l.id = :id and c.owner_id = :owner),
                updated as (
                    update lessons l set completed_at = current_timestamp, updated_at = current_timestamp
                    from owned o where l.id = o.id and o.completed_at is null returning l.completed_at, l.updated_at)
                select coalesce(u.completed_at, o.completed_at) as completed_at,
                       coalesce(u.updated_at, o.updated_at) as updated_at
                from owned o left join updated u on true
                """).param("id", lesson).param("owner", owner)
                .query((r, n) -> new Completion(instant(r, "completed_at"), instant(r, "updated_at"))).optional();
    }

    public boolean lockLessonRequest(String owner, UUID lesson) {
        return jdbc.sql("""
                select r.id from generation_requests r join courses c on c.request_id = r.id
                join modules m on m.course_id = c.id join lessons l on l.module_id = m.id
                where l.id = :id and c.owner_id = :owner and r.owner_id = :owner for update of r
                """).param("id", lesson).param("owner", owner).query(UUID.class).optional().isPresent();
    }

    /** Exercises of the given lessons, grouped by lesson then creation order. */
    public List<Exercise> exercises(String owner, Collection<UUID> lessons) {
        if (lessons.isEmpty()) {
            return List.of();
        }
        return jdbc.sql("select " + EXERCISE_COLUMNS + " from lesson_exercises e " + ACTIVITY_OWNER.formatted("e"))
                .param("owner", owner).param("lessons", lessons).query((r, n) -> new Exercise(
                        uuid(r, "id"), uuid(r, "lesson_id"), r.getString("type"), r.getString("difficulty"),
                        r.getString("title"), r.getString("objective"), r.getString("instructions_markdown"),
                        r.getString("content_markdown"), exercisePayload(r), instant(r, "created_at"),
                        instant(r, "updated_at"))).list();
    }

    /** Quizzes of the given lessons, grouped by lesson then creation order. */
    public List<QuizRow> quizzes(String owner, Collection<UUID> lessons) {
        if (lessons.isEmpty()) {
            return List.of();
        }
        return jdbc.sql("select " + QUIZ_COLUMNS + " from lesson_quizzes q " + ACTIVITY_OWNER.formatted("q"))
                .param("owner", owner).param("lessons", lessons).query((r, n) -> new QuizRow(
                        uuid(r, "id"), uuid(r, "lesson_id"), r.getString("type"), r.getString("difficulty"),
                        r.getString("title"), r.getString("objective"), json(r, "questions"),
                        instant(r, "created_at"), instant(r, "updated_at"))).list();
    }

    public List<ExerciseSolution> exerciseSolutions(String owner, UUID lesson) {
        return jdbc.sql("select e.id, e.correction_markdown from lesson_exercises e "
                        + ACTIVITY_OWNER.formatted("e"))
                .param("owner", owner).param("lessons", List.of(lesson))
                .query((r, n) -> new ExerciseSolution(uuid(r, "id"), r.getString("correction_markdown"))).list();
    }

    public record QuizRow(UUID id, UUID lessonId, String type, String difficulty, String title, String objective,
                   JsonNode questions, Instant createdAt, Instant updatedAt) {}

    private JdbcClient.StatementSpec owned(String sql, String owner, UUID id) {
        return jdbc.sql(sql).param("owner", owner).param("id", id);
    }

    private Summary summary(ResultSet row) throws SQLException {
        return new Summary(uuid(row, "id"), uuid(row, "request_id"), row.getString("language"),
                CourseStatus.valueOf(row.getString("status")), row.getString("title"), row.getString("synopsis"),
                row.getString("current_level"), row.getString("target_level"), instant(row, "created_at"),
                instant(row, "updated_at"));
    }

    private Module moduleRow(ResultSet row, int n) throws SQLException {
        return new Module(uuid(row, "id"), uuid(row, "course_id"), row.getInt("module_order"),
                row.getString("title"), row.getString("description"), json(row, "key_learning_points"),
                instant(row, "created_at"), instant(row, "updated_at"));
    }

    private Lesson lessonRow(ResultSet row, int n) throws SQLException {
        return new Lesson(uuid(row, "id"), uuid(row, "module_id"), row.getInt("lesson_order"),
                row.getString("title"), row.getString("type"), row.getInt("estimated_duration_minutes"),
                row.getString("learning_goal"), row.getBoolean("requires_diagram"), json(row, "technical_keywords"),
                row.getString("content_markdown"), instant(row, "completed_at"), instant(row, "created_at"),
                instant(row, "updated_at"));
    }

    private JsonNode json(ResultSet row, String name) throws SQLException {
        return com.courseai.api.common.jdbc.Rows.json(json, row, name);
    }

    private JsonNode exercisePayload(ResultSet row) throws SQLException {
        var stored = json(row, "payload");
        var payload = json.createObjectNode();
        for (var field : List.of("tasks", "resources", "hints")) {
            var value = stored.path(field);
            payload.set(field, value.isArray() ? value : json.createArrayNode());
        }
        for (var field : List.of("starterCode", "expectedOutput")) {
            payload.put(field, stored.path(field).asString());
        }
        return payload;
    }
}

/*
1. deleteCourse() : vérifier les contraintes de suppression en cascade dans PostgreSQL.
2. exercisePayload() : garantir que payload ne peut pas être SQL NULL, ou gérer ce cas.
3. lockLessonRequest() : vérifier que le verrouillage de generation_requests est bien le verrou approprié pour synchroniser les opérations concurrentes de complétion.
 */