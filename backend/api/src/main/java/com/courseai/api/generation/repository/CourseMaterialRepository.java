package com.courseai.api.generation.repository;

import java.util.ArrayList;
import java.util.List;
import java.util.Optional;
import java.util.UUID;

import com.courseai.api.common.http.ApiException;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Repository;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

import static com.courseai.api.generation.model.GenerationJson.*;
import static com.courseai.api.generation.model.GenerationModels.*;

@Repository
public class CourseMaterialRepository {

    /** Defined once in the database (migration V024) and shared with the view and the tracking snapshot. */
    private static final String HAS_CONTENT = "lesson_has_content(l.id, l.content_markdown)";

    private final JdbcClient jdbc;
    private final JsonMapper json;

    CourseMaterialRepository(JdbcClient jdbc, JsonMapper json) {
        this.jdbc = jdbc;
        this.json = json;
    }

    public record CourseRef(UUID id, String status, boolean complete) {}

    public Optional<CourseRef> course(UUID request) {
        return jdbc.sql("""
                select c.id, c.status, s.content_complete as complete
                from courses c join course_content_states s on s.course_id = c.id where c.request_id = :request
                """).param("request", request).query((r, n) -> new CourseRef(
                        r.getObject("id", UUID.class), r.getString("status"), r.getBoolean("complete"))).optional();
    }

    public UUID requestFor(String owner, Kind kind, UUID id) {
        boolean lesson = kind == Kind.lesson_content;
        String join = lesson ? "join lessons l on l.module_id = m.id where l.id = :id"
                : "where m.id = :id";
        return jdbc.sql("select c.request_id from courses c join modules m on m.course_id = c.id "
                        + join + " and c.owner_id = :owner")
                .param("id", id).param("owner", owner).query(UUID.class).optional()
                .orElseThrow(() -> ApiException.notFound(lesson ? "lesson" : "module"));
    }

    public List<UUID> moduleLessons(UUID module) {
        return jdbc.sql("select id from lessons where module_id = :id order by lesson_order")
                .param("id", module).query(UUID.class).list();
    }

    public List<UUID> missingPlans(UUID course) {
        return jdbc.sql("""
                select m.id from modules m where m.course_id = :course
                  and not exists(select from lessons l where l.module_id = m.id) order by m.module_order
                """).param("course", course).query(UUID.class).list();
    }

    public List<UUID> missingContents(UUID course) {
        return jdbc.sql("""
                select l.id from lessons l join modules m on m.id = l.module_id
                where m.course_id = :course and not (%s) order by m.module_order, l.lesson_order
                """.formatted(HAS_CONTENT)).param("course", course).query(UUID.class).list();
    }

    public JsonNode input(Request request, Job job) {
        boolean lesson = job.kind() != Kind.lesson_plan;
        // A lesson plan reads its module only; a lesson job reads exactly its lesson.
        String select = """
                select jsonb_build_object(
                    'Course', jsonb_build_object('ID', c.id, 'RequestID', c.request_id, 'Language', c.language,
                        'Status', c.status, 'Title', c.title, 'Synopsis', c.synopsis, 'TargetAudience', c.target_audience,
                        'CurrentLevel', c.current_level, 'TargetLevel', c.target_level, 'Prerequisites', c.prerequisites,
                        'Goals', c.goals, 'AcquiredSkills', c.acquired_skills, 'FinalProjectTitle', c.final_project_title,
                        'FinalProjectDescription', c.final_project_description,
                        'FinalProjectConstraints', c.final_project_constraints),
                    'Module', jsonb_build_object('ID', m.id, 'CourseID', m.course_id, 'Order', m.module_order,
                        'Title', m.title, 'Description', m.description, 'KeyLearningPoints', m.key_learning_points),
                    'Lesson', case when l.id is not null then jsonb_build_object('ID', l.id, 'ModuleID', l.module_id,
                        'Order', l.lesson_order, 'Title', l.title, 'Type', l.type, 'LearningGoal', l.learning_goal,
                        'EstimatedDurationMinutes', l.estimated_duration_minutes,
                        'RequiresDiagram', l.requires_diagram, 'TechnicalKeywords', l.technical_keywords) end)::text
                from courses c join modules m on m.course_id = c.id
                %s
                where c.request_id = :request and %s
                """.formatted(lesson ? "join lessons l on l.module_id = m.id" : "left join lessons l on false",
                lesson ? "l.id = :target" : "m.id = :target");
        return json.readTree(jdbc.sql(select).param("request", request.id()).param("target", job.targetId())
                .query(String.class).optional().orElseThrow(() -> new IllegalStateException("missing generation target")));
    }

    public List<UUID> createArchitecture(Request request, JsonNode result) {
        var course = field(result, "Course");
        var modules = array(course, "Modules");
        if (modules.isEmpty()) {
            throw new IllegalArgumentException("worker did not produce modules");
        }
        var id = UUID.randomUUID();
        jdbc.sql("""
                insert into courses(id, request_id, owner_id, language, status, initial_user_prompt, title, synopsis,
                    target_audience, current_level, target_level, prerequisites, goals, acquired_skills,
                    final_project_title, final_project_description, final_project_constraints, raw_architecture_output)
                values (:id, :request, :owner, cast(:language as course_language), 'lessons_generating', :prompt,
                    :title, :synopsis, :audience, cast(:current as level), cast(:target as level), cast(:prereq as jsonb),
                    cast(:goals as jsonb), cast(:skills as jsonb), :projectTitle, :projectDescription,
                    cast(:constraints as jsonb), cast(:raw as jsonb))
                """).param("id", id).param("request", request.id()).param("owner", request.owner())
                .param("language", required(course, "Language")).param("prompt", request.prompt())
                .param("title", required(course, "Title")).param("synopsis", required(course, "Synopsis"))
                .param("audience", field(course, "TargetAudience").asString(null))
                .param("current", required(course, "CurrentLevel")).param("target", required(course, "TargetLevel"))
                .param("prereq", array(course, "Prerequisites").toString()).param("goals", array(course, "Goals").toString())
                .param("skills", array(course, "AcquiredSkills").toString())
                .param("projectTitle", field(course, "FinalProjectTitle").asString(null))
                .param("projectDescription", field(course, "FinalProjectDescription").asString(null))
                .param("constraints", array(course, "FinalProjectConstraints").toString())
                .param("raw", field(result, "Raw").toString()).update();
        var rows = json.createArrayNode();
        var ids = new ArrayList<UUID>();
        for (var module : modules) {
            var moduleId = UUID.randomUUID();
            rows.addObject().put("id", moduleId.toString()).put("module_order", field(module, "Order").asInt())
                    .put("title", required(module, "Title")).put("description", required(module, "Description"))
                    .set("key_learning_points", array(module, "KeyLearningPoints"));
            ids.add(moduleId);
        }
        // One statement for all modules: the revision trigger runs once.
        jdbc.sql("""
                insert into modules(id, course_id, module_order, title, description, key_learning_points)
                select x.id, :course, x.module_order, x.title, x.description, x.key_learning_points
                from jsonb_to_recordset(cast(:rows as jsonb))
                  as x(id uuid, module_order int, title text, description text, key_learning_points jsonb)
                """).param("course", id).param("rows", rows.toString()).update();
        return ids;
    }

    public List<UUID> createLessonPlan(UUID module, JsonNode result) {
        var lessons = array(result, "Lessons");
        if (lessons.isEmpty()) {
            throw new IllegalArgumentException("worker did not produce lessons");
        }
        var rows = json.createArrayNode();
        var ids = new ArrayList<UUID>();
        for (var lesson : lessons) {
            var id = UUID.randomUUID();
            rows.addObject().put("id", id.toString()).put("lesson_order", field(lesson, "Order").asInt())
                    .put("title", required(lesson, "Title")).put("type", required(lesson, "Type"))
                    .put("estimated_duration_minutes", field(lesson, "EstimatedDurationMinutes").asInt())
                    .put("learning_goal", required(lesson, "LearningGoal"))
                    .put("requires_diagram", field(lesson, "RequiresDiagram").asBoolean())
                    .set("technical_keywords", array(lesson, "TechnicalKeywords"));
            ids.add(id);
        }
        jdbc.sql("""
                insert into lessons(id, module_id, lesson_order, title, type, estimated_duration_minutes,
                    learning_goal, requires_diagram, technical_keywords)
                select x.id, :module, x.lesson_order, x.title, cast(x.type as lesson_type), x.estimated_duration_minutes,
                    x.learning_goal, x.requires_diagram, x.technical_keywords
                from jsonb_to_recordset(cast(:rows as jsonb)) as x(id uuid, lesson_order int, title text, type text,
                    estimated_duration_minutes int, learning_goal text, requires_diagram boolean, technical_keywords jsonb)
                """).param("module", module).param("rows", rows.toString()).update();
        jdbc.sql("update modules set raw_lessons_plan_output = cast(:raw as jsonb), updated_at = current_timestamp where id = :id")
                .param("id", module).param("raw", field(result, "Raw").toString()).update();
        return ids;
    }

    public void saveLessonContent(UUID lesson, JsonNode result) {
        jdbc.sql("""
                update lessons set content_markdown = :content, raw_content_output = cast(:raw as jsonb),
                  completed_at = null, updated_at = current_timestamp where id = :id
                """).param("id", lesson).param("content", required(result, "ContentMarkdown"))
                .param("raw", field(result, "Raw").toString()).update();
        jdbc.sql("delete from lesson_exercises where lesson_id = :id").param("id", lesson).update();
        jdbc.sql("delete from lesson_quizzes where lesson_id = :id").param("id", lesson).update();
        var exercises = json.createArrayNode();
        for (var exercise : array(result, "Exercises")) {
            exercises.addObject().put("type", required(exercise, "Type"))
                    .put("difficulty", required(exercise, "Difficulty")).put("title", required(exercise, "Title"))
                    .put("objective", required(exercise, "Objective"))
                    .put("instructions_markdown", required(exercise, "InstructionsMarkdown"))
                    .put("content_markdown", value(exercise, "ContentMarkdown"))
                    .put("correction_markdown", required(exercise, "CorrectionMarkdown"))
                    .set("payload", copy(field(exercise, "Payload")));
        }
        if (!exercises.isEmpty()) {
            jdbc.sql("""
                    insert into lesson_exercises(lesson_id, type, difficulty, title, objective, instructions_markdown,
                            content_markdown, correction_markdown, payload)
                    select :id, cast(x.type as exercise_type), cast(x.difficulty as activity_difficulty), x.title,
                            x.objective, x.instructions_markdown, x.content_markdown, x.correction_markdown, x.payload
                    from jsonb_to_recordset(cast(:rows as jsonb)) as x(type text, difficulty text, title text,
                            objective text, instructions_markdown text, content_markdown text,
                            correction_markdown text, payload jsonb)
                    """).param("id", lesson).param("rows", exercises.toString()).update();
        }
        var quizzes = json.createArrayNode();
        for (var quiz : array(result, "Quizzes")) {
            quizzes.addObject().put("type", required(quiz, "Type"))
                    .put("difficulty", required(quiz, "Difficulty")).put("title", required(quiz, "Title"))
                    .put("objective", required(quiz, "Objective")).set("questions", array(quiz, "Questions"));
        }
        if (!quizzes.isEmpty()) {
            jdbc.sql("""
                    insert into lesson_quizzes(lesson_id, type, difficulty, title, objective, questions)
                    select :id, cast(x.type as quiz_type), cast(x.difficulty as activity_difficulty), x.title,
                            x.objective, x.questions
                    from jsonb_to_recordset(cast(:rows as jsonb)) as x(type text, difficulty text, title text,
                            objective text, questions jsonb)
                    """).param("id", lesson).param("rows", quizzes.toString()).update();
        }
    }

    public void updateStatus(UUID request, String state) {
        jdbc.sql("""
                update courses set status = cast(:state as course_generation_status), updated_at = current_timestamp
                where request_id = :request and status <> cast(:state as course_generation_status)
                """).param("request", request).param("state", state).update();
    }

    private static String required(JsonNode object, String field) {
        String value = value(object, field);
        if (value.isBlank()) {
            throw new IllegalArgumentException("missing generated " + field);
        }
        return value;
    }
}
