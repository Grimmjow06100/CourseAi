package com.courseai.api.catalog.repository;

import java.sql.ResultSet;
import java.sql.SQLException;
import java.time.Instant;
import java.util.List;
import java.util.Optional;
import java.util.UUID;

import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Repository;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;
import com.courseai.api.catalog.model.CatalogModels.Module;

import static com.courseai.api.catalog.model.CatalogModels.*;

@Repository
public class CatalogRepository {

    private static final String COURSE_FILTER = """
            from courses c where c.owner_id = :owner
              and (:status = '' or c.status::text = :status)
              and (:language = '' or c.language::text = :language)
              and (:search = '' or c.title ilike '%' || :search || '%' or c.synopsis ilike '%' || :search || '%')
            """;
    private static final String MODULE_OWNER = """
            from modules m join courses c on c.id = m.course_id
            where c.owner_id = :owner and
            """;
    private static final String LESSON_OWNER = """
            from lessons l join modules m on m.id = l.module_id join courses c on c.id = m.course_id
            where c.owner_id = :owner and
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
        return filtered("select c.* " + COURSE_FILTER + order + " limit :limit offset :offset", owner, filter)
                .param("limit", filter.pagination().size()).param("offset", filter.pagination().offset())
                .query((row, rowNum) -> summary(row)).list();
    }

    public long count(String owner, CourseFilter filter) {
        return filtered("select count(*) " + COURSE_FILTER, owner, filter).query(Long.class).single();
    }

    private JdbcClient.StatementSpec filtered(String sql, String owner, CourseFilter filter) {
        return jdbc.sql(sql).param("owner", owner).param("status", filter.status())
                .param("language", filter.language()).param("search", filter.search());
    }

    public Optional<Course> course(String owner, UUID id) {
        return jdbc.sql("select * from courses where owner_id = :owner and id = :id")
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
        return owned("select m.* " + MODULE_OWNER + " m.id = :id", owner, id).query(this::moduleRow).optional();
    }

    public List<Module> modules(String owner, UUID course) {
        return owned("select m.* " + MODULE_OWNER + " c.id = :id order by m.module_order", owner, course)
                .query(this::moduleRow).list();
    }

    public Optional<Lesson> lesson(String owner, UUID id) {
        return owned("select l.* " + LESSON_OWNER + " l.id = :id", owner, id).query(this::lessonRow).optional();
    }

    public List<Lesson> lessons(String owner, UUID module) {
        return owned("select l.* " + LESSON_OWNER + " m.id = :id order by l.lesson_order", owner, module)
                .query(this::lessonRow).list();
    }

    public void markComplete(String owner, UUID lesson) {
        jdbc.sql("""
                update lessons l set completed_at = current_timestamp, updated_at = current_timestamp
                where l.id = :id and l.completed_at is null and exists (
                    select from modules m join courses c on c.id = m.course_id
                    where m.id = l.module_id and c.owner_id = :owner)
                """).param("id", lesson).param("owner", owner).update();
    }

    public boolean lockLessonRequest(String owner, UUID lesson) {
        return jdbc.sql("""
                select r.id from generation_requests r join courses c on c.request_id = r.id
                join modules m on m.course_id = c.id join lessons l on l.module_id = m.id
                where l.id = :id and c.owner_id = :owner and r.owner_id = :owner for update of r
                """).param("id", lesson).param("owner", owner).query(UUID.class).optional().isPresent();
    }

    public List<Exercise> exercises(UUID lesson) {
        return jdbc.sql("select * from lesson_exercises where lesson_id = :id order by created_at, id")
                .param("id", lesson).query((r, n) -> new Exercise(
                        uuid(r, "id"), lesson, r.getString("type"), r.getString("difficulty"),
                        r.getString("title"), r.getString("objective"), r.getString("instructions_markdown"),
                        r.getString("content_markdown"), exercisePayload(r), time(r, "created_at"),
                        time(r, "updated_at"))).list();
    }

    public List<QuizRow> quizzes(UUID lesson) {
        return jdbc.sql("select * from lesson_quizzes where lesson_id = :id order by created_at, id")
                .param("id", lesson).query((r, n) -> new QuizRow(
                        uuid(r, "id"), lesson, r.getString("type"), r.getString("difficulty"),
                        r.getString("title"), r.getString("objective"), json(r, "questions"),
                        time(r, "created_at"), time(r, "updated_at"))).list();
    }

    public List<ExerciseSolution> exerciseSolutions(UUID lesson) {
        return jdbc.sql("select id, correction_markdown from lesson_exercises where lesson_id = :id order by created_at, id")
                .param("id", lesson).query((r, n) -> new ExerciseSolution(uuid(r, "id"), r.getString("correction_markdown")))
                .list();
    }

    public record QuizRow(UUID id, UUID lessonId, String type, String difficulty, String title, String objective,
                   JsonNode questions, Instant createdAt, Instant updatedAt) {}

    private JdbcClient.StatementSpec owned(String sql, String owner, UUID id) {
        return jdbc.sql(sql).param("owner", owner).param("id", id);
    }

    private Summary summary(ResultSet row) throws SQLException {
        return new Summary(uuid(row, "id"), uuid(row, "request_id"), row.getString("language"),
                row.getString("status"), row.getString("title"), row.getString("synopsis"),
                row.getString("current_level"), row.getString("target_level"), time(row, "created_at"),
                time(row, "updated_at"));
    }

    private Module moduleRow(ResultSet row, int n) throws SQLException {
        return new Module(uuid(row, "id"), uuid(row, "course_id"), row.getInt("module_order"),
                row.getString("title"), row.getString("description"), json(row, "key_learning_points"),
                time(row, "created_at"), time(row, "updated_at"));
    }

    private Lesson lessonRow(ResultSet row, int n) throws SQLException {
        return new Lesson(uuid(row, "id"), uuid(row, "module_id"), row.getInt("lesson_order"),
                row.getString("title"), row.getString("type"), row.getInt("estimated_duration_minutes"),
                row.getString("learning_goal"), row.getBoolean("requires_diagram"), json(row, "technical_keywords"),
                row.getString("content_markdown"), time(row, "completed_at"), time(row, "created_at"),
                time(row, "updated_at"));
    }

    private JsonNode json(ResultSet row, String name) throws SQLException {
        return json.readTree(row.getString(name));
    }

    private JsonNode exercisePayload(ResultSet row) throws SQLException {
        var stored = json(row, "payload");
        var payload = json.createObjectNode();
        for (var field : List.of("tasks", "resources", "hints")) {
            var value = stored.path(field);
            payload.set(field, value.isArray() ? value : json.createArrayNode());
        }
        for (var field : List.of("starterCode", "expectedOutput")) {
            payload.put(field, stored.path(field).asText(null));
        }
        return payload;
    }

    private static UUID uuid(ResultSet row, String name) throws SQLException {
        return row.getObject(name, UUID.class);
    }

    private static Instant time(ResultSet row, String name) throws SQLException {
        var value = row.getTimestamp(name, java.util.Calendar.getInstance(java.util.TimeZone.getTimeZone("UTC")));
        return value == null ? null : value.toInstant();
    }
}
