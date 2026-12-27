package com.courseai.api.catalog.repository;

import java.sql.ResultSet;
import java.sql.SQLException;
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

    /** Share of the passed quizzes, with one quiz per lesson, one per module and the final one. */
    private static final String PROGRESS = """
            (select count(*) from quizzes q join quiz_states s on s.quiz_id = q.id
             where q.course_id = c.id and s.passed) * 100
            / ((select count(*) from lessons l join modules m on m.id = l.module_id where m.course_id = c.id)
               + (select count(*) from modules m where m.course_id = c.id) + 1) as progress_percent""";
    private static final String SUMMARY_COLUMNS = """
            c.id, c.request_id, c.language, c.status, c.title, c.synopsis, c.current_level, c.target_level,
            c.created_at, c.updated_at,
            """ + PROGRESS;
    private static final String COURSE_COLUMNS = SUMMARY_COLUMNS + """
            , c.initial_user_prompt, c.target_audience, c.prerequisites, c.goals, c.acquired_skills""";
    private static final String MODULE_COLUMNS = """
            m.id, m.course_id, m.module_order, m.title, m.description, m.key_learning_points, m.created_at,
            m.updated_at""";
    private static final String LESSON_COLUMNS = """
            l.id, l.module_id, l.lesson_order, l.title, l.learning_goal, l.estimated_minutes, l.technical_keywords,
            l.content_mdx, l.mdx_components_version, l.key_takeaways, l.created_at, l.updated_at,
            q.id as quiz_id, coalesce(s.passed, false) as passed""";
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
            left join quizzes q on q.lesson_id = l.id left join quiz_states s on s.quiz_id = q.id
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
                        json(r, "goals"), json(r, "acquired_skills"))).optional();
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

    public Optional<LessonDetail> lesson(String owner, UUID id) {
        return owned("select " + LESSON_COLUMNS + " " + LESSON_OWNER + " l.id = :id", owner, id)
                .query(this::lessonRow).optional();
    }

    public List<LessonDetail> lessons(String owner, UUID module) {
        return owned("select " + LESSON_COLUMNS + " " + LESSON_OWNER + " m.id = :id order by l.lesson_order",
                owner, module).query(this::lessonRow).list();
    }

    /** Every lesson of a course in reading order, in one query. */
    public List<LessonDetail> courseLessons(String owner, UUID course) {
        return owned("select " + LESSON_COLUMNS + " " + LESSON_OWNER
                + " c.id = :id order by m.module_order, l.lesson_order", owner, course).query(this::lessonRow).list();
    }

    /** State of the module quizzes and of the final quiz, whose module is null. */
    public record QuizRow(UUID moduleId, QuizState state) {}

    public List<QuizRow> quizzes(String owner, UUID course) {
        return owned("""
                select q.module_id, q.id, s.unlocked, s.passed from quizzes q join quiz_states s on s.quiz_id = q.id
                join courses c on c.id = q.course_id
                where c.owner_id = :owner and c.id = :id and q.scope <> 'lesson'
                """, owner, course).query((r, n) -> new QuizRow(uuid(r, "module_id"),
                        new QuizState(uuid(r, "id"), r.getBoolean("unlocked"), r.getBoolean("passed")))).list();
    }
    private JdbcClient.StatementSpec owned(String sql, String owner, UUID id) {
        return jdbc.sql(sql).param("owner", owner).param("id", id);
    }

    private Summary summary(ResultSet row) throws SQLException {
        return new Summary(uuid(row, "id"), uuid(row, "request_id"), row.getString("language"),
                CourseStatus.valueOf(row.getString("status")), row.getString("title"), row.getString("synopsis"),
                row.getString("current_level"), row.getString("target_level"),
                row.getInt("progress_percent"), instant(row, "created_at"), instant(row, "updated_at"));
    }

    private Module moduleRow(ResultSet row, int n) throws SQLException {
        return new Module(uuid(row, "id"), uuid(row, "course_id"), row.getInt("module_order"),
                row.getString("title"), row.getString("description"), json(row, "key_learning_points"),
                instant(row, "created_at"), instant(row, "updated_at"));
    }

    private LessonDetail lessonRow(ResultSet row, int n) throws SQLException {
        return new LessonDetail(uuid(row, "id"), uuid(row, "module_id"), row.getInt("lesson_order"),
                row.getString("title"), row.getString("learning_goal"), row.getInt("estimated_minutes"),
                json(row, "technical_keywords"), row.getString("content_mdx"), row.getInt("mdx_components_version"),
                json(row, "key_takeaways"), uuid(row, "quiz_id"), row.getBoolean("passed"),
                instant(row, "created_at"), instant(row, "updated_at"));
    }

    private JsonNode json(ResultSet row, String name) throws SQLException {
        return com.courseai.api.common.jdbc.Rows.json(json, row, name);
    }
}
