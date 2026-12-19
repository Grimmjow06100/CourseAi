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

    private static final String HAS_CONTENT = """
            (nullif(btrim(l.content_markdown), '') is not null
              or exists(select from lesson_exercises e where e.lesson_id = l.id)
              or exists(select from lesson_quizzes q where q.lesson_id = l.id))
            """;

    private final JdbcClient jdbc;
    private final JsonMapper json;

    CourseMaterialRepository(JdbcClient jdbc, JsonMapper json) {
        this.jdbc = jdbc;
        this.json = json;
    }

    public record CourseRef(UUID id, String status, boolean complete) {}

    public Optional<CourseRef> course(UUID request) {
        return jdbc.sql("""
                select c.id, c.status, exists(select from modules m where m.course_id = c.id)
                  and not exists(select from modules m where m.course_id = c.id
                                 and not exists(select from lessons l where l.module_id = m.id))
                  and not exists(select from modules m join lessons l on l.module_id = m.id
                                 where m.course_id = c.id and not (%s)) as complete
                from courses c where c.request_id = :request
                """.formatted(HAS_CONTENT)).param("request", request).query((r, n) -> new CourseRef(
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
                from courses c join modules m on m.course_id = c.id left join lessons l on l.module_id = m.id
                where c.request_id = :request and %s limit 1
                """.formatted(job.kind() == Kind.lesson_plan ? "m.id = :target" : "l.id = :target");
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
                    final_project_title, final_project_description, final_project_constraints, raw_architecture_output,
                    updated_at)
                values (:id, :request, :owner, cast(:language as course_language), 'lessons_generating', :prompt,
                    :title, :synopsis, :audience, cast(:current as level), cast(:target as level), cast(:prereq as jsonb),
                    cast(:goals as jsonb), cast(:skills as jsonb), :projectTitle, :projectDescription,
                    cast(:constraints as jsonb), cast(:raw as jsonb), current_timestamp)
                """).param("id", id).param("request", request.id()).param("owner", request.owner())
                .param("language", required(course, "Language")).param("prompt", request.prompt())
                .param("title", required(course, "Title")).param("synopsis", required(course, "Synopsis"))
                .param("audience", field(course, "TargetAudience").asText(null))
                .param("current", required(course, "CurrentLevel")).param("target", required(course, "TargetLevel"))
                .param("prereq", array(course, "Prerequisites").toString()).param("goals", array(course, "Goals").toString())
                .param("skills", array(course, "AcquiredSkills").toString())
                .param("projectTitle", field(course, "FinalProjectTitle").asText(null))
                .param("projectDescription", field(course, "FinalProjectDescription").asText(null))
                .param("constraints", array(course, "FinalProjectConstraints").toString())
                .param("raw", field(result, "Raw").toString()).update();
        var ids = new ArrayList<UUID>();
        for (var module : modules) {
            var moduleId = UUID.randomUUID();
            jdbc.sql("""
                    insert into modules(id, course_id, module_order, title, description, key_learning_points, updated_at)
                    values (:id, :course, :order, :title, :description, cast(:points as jsonb), current_timestamp)
                    """).param("id", moduleId).param("course", id).param("order", field(module, "Order").asInt())
                    .param("title", required(module, "Title")).param("description", required(module, "Description"))
                    .param("points", array(module, "KeyLearningPoints").toString()).update();
            ids.add(moduleId);
        }
        return ids;
    }

    public List<UUID> createLessonPlan(UUID module, JsonNode result) {
        var lessons = array(result, "Lessons");
        if (lessons.isEmpty()) {
            throw new IllegalArgumentException("worker did not produce lessons");
        }
        var ids = new ArrayList<UUID>();
        for (var lesson : lessons) {
            var id = UUID.randomUUID();
            jdbc.sql("""
                    insert into lessons(id, module_id, lesson_order, title, type, estimated_duration_minutes,
                        learning_goal, requires_diagram, technical_keywords, updated_at)
                    values (:id, :module, :order, :title, cast(:type as lesson_type), :minutes, :goal, :diagram,
                        cast(:keywords as jsonb), current_timestamp)
                    """).param("id", id).param("module", module).param("order", field(lesson, "Order").asInt())
                    .param("title", required(lesson, "Title")).param("type", required(lesson, "Type"))
                    .param("minutes", field(lesson, "EstimatedDurationMinutes").asInt())
                    .param("goal", required(lesson, "LearningGoal")).param("diagram", field(lesson, "RequiresDiagram").asBoolean())
                    .param("keywords", array(lesson, "TechnicalKeywords").toString()).update();
            ids.add(id);
        }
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
        for (var exercise : array(result, "Exercises")) {
            jdbc.sql("""
                    insert into lesson_exercises(lesson_id, type, difficulty, title, objective, instructions_markdown,
                            content_markdown, correction_markdown, payload, updated_at)
                    values (:id, cast(:type as exercise_type), cast(:difficulty as activity_difficulty), :title,
                            :objective, :instructions, :content, :correction, cast(:payload as jsonb), current_timestamp)
                    """).param("id", lesson).param("type", required(exercise, "Type"))
                    .param("difficulty", required(exercise, "Difficulty")).param("title", required(exercise, "Title"))
                    .param("objective", required(exercise, "Objective")).param("instructions", required(exercise, "InstructionsMarkdown"))
                    .param("content", value(exercise, "ContentMarkdown")).param("correction", required(exercise, "CorrectionMarkdown"))
                    .param("payload", copy(field(exercise, "Payload")).toString()).update();
        }
        for (var quiz : array(result, "Quizzes")) {
            jdbc.sql("""
                    insert into lesson_quizzes(lesson_id, type, difficulty, title, objective, questions, updated_at)
                    values (:id, cast(:type as quiz_type), cast(:difficulty as activity_difficulty), :title,
                            :objective, cast(:questions as jsonb), current_timestamp)
                    """).param("id", lesson).param("type", required(quiz, "Type"))
                    .param("difficulty", required(quiz, "Difficulty")).param("title", required(quiz, "Title"))
                    .param("objective", required(quiz, "Objective")).param("questions", array(quiz, "Questions").toString())
                    .update();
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
