package com.courseai.api.generation.repository;

import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Optional;
import java.util.UUID;

import com.courseai.api.catalog.model.CatalogModels.CourseStatus;
import com.courseai.api.common.http.ApiException;
import com.courseai.api.generation.config.GenerationProperties;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Repository;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;
import tools.jackson.databind.node.ObjectNode;

import static com.courseai.api.generation.model.GenerationJson.*;
import static com.courseai.api.generation.model.GenerationModels.*;

@Repository
public class CourseMaterialRepository {

    /** Defined once in the database (migration V029) and shared with the view and the tracking snapshot. */
    private static final String HAS_CONTENT = "lesson_has_content(l.content_mdx)";

    /** Course, module and catalog documents shared by the commands sent to the worker. */
    private static final String COURSE_CONTEXT = """
            jsonb_build_object('title', c.title, 'synopsis', c.synopsis, 'language', c.language,
                'currentLevel', c.current_level, 'targetLevel', c.target_level, 'prerequisites', c.prerequisites,
                'goals', c.goals, 'acquiredSkills', c.acquired_skills,
                'learner', coalesce(r.confirmed_brief -> 'learner', '{}'), 'scope', coalesce(r.confirmed_brief -> 'scope', '{}'),
                'successCriteria', coalesce(r.confirmed_brief #> '{assessment,successCriteria}', '[]'))""";
    private static final String MODULE = """
            jsonb_build_object('order', m.module_order, 'title', m.title, 'description', m.description,
                'keyLearningPoints', m.key_learning_points)""";
    private static final String COURSE = " from courses c join generation_requests r on r.id = c.request_id ";

    private final JdbcClient jdbc;
    private final JsonMapper json;
    private final GenerationProperties.QuizQuestions questions;

    CourseMaterialRepository(JdbcClient jdbc, JsonMapper json, GenerationProperties properties) {
        this.jdbc = jdbc;
        this.json = json;
        this.questions = properties.quizQuestions();
    }

    public record CourseRef(UUID id, CourseStatus status, boolean complete) {}

    public Optional<CourseRef> course(UUID request) {
        return jdbc.sql("""
                select c.id, c.status, s.content_complete as complete
                from courses c join course_content_states s on s.course_id = c.id where c.request_id = :request
                """).param("request", request).query((r, n) -> new CourseRef(
                        r.getObject("id", UUID.class), CourseStatus.valueOf(r.getString("status")), r.getBoolean("complete"))).optional();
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

    /** Modules whose lessons are all written and that have no quiz yet. */
    public List<UUID> modulesReadyForQuiz(UUID course) {
        return jdbc.sql("""
                select m.id from modules m where m.course_id = :course
                  and exists (select from lessons l where l.module_id = m.id)
                  and not exists (select from lessons l where l.module_id = m.id and not (%s))
                  and not exists (select from quizzes q where q.module_id = m.id) order by m.module_order
                """.formatted(HAS_CONTENT)).param("course", course).query(UUID.class).list();
    }

    /** Reports whether every module has its quiz while the final quiz is missing. */
    public boolean readyForCourseQuiz(UUID course) {
        return jdbc.sql("""
                select exists (select from modules m where m.course_id = :course)
                  and not exists (select from modules m where m.course_id = :course
                      and not exists (select from quizzes q where q.module_id = m.id))
                  and not exists (select from quizzes q where q.course_id = :course and q.scope = 'course')
                """).param("course", course).query(Boolean.class).single();
    }

    /** Input of one content job. The names are the json tags of the worker contract. */
    public JsonNode input(Request request, Job job) {
        String select = switch (job.kind()) {
            case lesson_plan -> "select jsonb_build_object('course', " + COURSE_CONTEXT + ", 'module', " + MODULE + """
                    , 'modules', (select jsonb_agg(jsonb_build_object('order', o.module_order, 'title', o.title)
                        order by o.module_order) from modules o where o.course_id = c.id))::text
                    """ + COURSE + "join modules m on m.course_id = c.id where m.id = :target";
            case lesson_content -> "select jsonb_build_object('course', " + COURSE_CONTEXT + ", 'module', " + MODULE + """
                    , 'lessons', (select jsonb_agg(jsonb_build_object('order', o.lesson_order, 'title', o.title)
                        order by o.lesson_order) from lessons o where o.module_id = m.id),
                    'lesson', jsonb_build_object('order', l.lesson_order, 'title', l.title,
                        'learningGoal', l.learning_goal, 'estimatedMinutes', l.estimated_minutes,
                        'technicalKeywords', l.technical_keywords),
                    'catalog', v.catalog)::text
                    """ + COURSE + """
                    join modules m on m.course_id = c.id join lessons l on l.module_id = m.id
                    join mdx_catalog_versions v on v.version = l.mdx_components_version where l.id = :target""";
            case module_quiz -> quizInput("m.id = :target");
            case course_quiz -> quizInput("c.id = :target");
            default -> throw new IllegalArgumentException("no content input for " + job.kind());
        };
        var input = (ObjectNode) json.readTree(jdbc.sql(select + " and r.id = :request")
                .param("request", request.id()).param("target", job.targetId())
                .query(String.class).optional().orElseThrow(() -> new IllegalStateException("missing generation target")));
        var range = switch (job.kind()) {
            case lesson_content -> questions.lesson();
            case module_quiz -> questions.module();
            case course_quiz -> questions.course();
            default -> null;
        };
        if (range != null) {
            input.putObject("questionRange").put("min", range.min()).put("max", range.max());
        }
        return input;
    }

    private static String quizInput(String target) {
        return "select jsonb_build_object('course', x.context, 'modules', x.modules)::text from (select "
                + COURSE_CONTEXT + """
                 as context, r.id as request, jsonb_agg(jsonb_build_object('order', m.module_order, 'title', m.title, 'lessons',
                    (select jsonb_agg(jsonb_build_object('id', l.id, 'order', l.lesson_order, 'title', l.title,
                        'learningGoal', l.learning_goal, 'keyTakeaways', l.key_takeaways) order by l.lesson_order)
                     from lessons l where l.module_id = m.id)) order by m.module_order) as modules
                """ + COURSE + "join modules m on m.course_id = c.id where " + target + " group by c.id, r.id) x, "
                + "generation_requests r where r.id = x.request";
    }
    public List<UUID> createArchitecture(Request request, JsonNode result) {
        var course = field(result, "course");
        var modules = array(course, "modules");
        if (modules.isEmpty()) {
            throw new IllegalArgumentException("worker did not produce modules");
        }
        var id = UUID.randomUUID();
        jdbc.sql("""
                insert into courses(id, request_id, owner_id, language, status, initial_user_prompt, title, synopsis,
                    target_audience, current_level, target_level, prerequisites, goals, acquired_skills,
                    raw_architecture_output, mdx_catalog_version)
                values (:id, :request, :owner, cast(:language as course_language), 'lessons_generating', :prompt,
                    :title, :synopsis, :audience, cast(:current as level), cast(:target as level), cast(:prereq as jsonb),
                    cast(:goals as jsonb), cast(:skills as jsonb), cast(:raw as jsonb),
                    (select mdx_catalog_version from generation_requests where id = :request))
                """).param("id", id).param("request", request.id()).param("owner", request.owner())
                .param("language", required(course, "language")).param("prompt", request.prompt())
                .param("title", required(course, "title")).param("synopsis", required(course, "synopsis"))
                .param("audience", field(course, "targetAudience").asString(null))
                .param("current", required(course, "currentLevel")).param("target", required(course, "targetLevel"))
                .param("prereq", array(course, "prerequisites").toString()).param("goals", array(course, "goals").toString())
                .param("skills", array(course, "acquiredSkills").toString())
                .param("raw", field(result, "raw").toString()).update();
        var rows = json.createArrayNode();
        var ids = new ArrayList<UUID>();
        for (var module : modules) {
            var moduleId = UUID.randomUUID();
            rows.addObject().put("id", moduleId.toString()).put("module_order", field(module, "order").asInt())
                    .put("title", required(module, "title")).put("description", required(module, "description"))
                    .set("key_learning_points", array(module, "keyLearningPoints"));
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
        var lessons = array(result, "lessons");
        if (lessons.isEmpty()) {
            throw new IllegalArgumentException("worker did not produce lessons");
        }
        var rows = json.createArrayNode();
        var ids = new ArrayList<UUID>();
        for (var lesson : lessons) {
            var id = UUID.randomUUID();
            rows.addObject().put("id", id.toString()).put("lesson_order", field(lesson, "order").asInt())
                    .put("title", required(lesson, "title"))
                    .put("estimated_minutes", field(lesson, "estimatedMinutes").asInt())
                    .put("learning_goal", required(lesson, "learningGoal"))
                    .set("technical_keywords", array(lesson, "technicalKeywords"));
            ids.add(id);
        }
        jdbc.sql("""
                insert into lessons(id, module_id, lesson_order, title, estimated_minutes, learning_goal,
                    technical_keywords, mdx_components_version)
                select x.id, m.id, x.lesson_order, x.title, x.estimated_minutes, x.learning_goal,
                    x.technical_keywords, c.mdx_catalog_version
                from modules m join courses c on c.id = m.course_id
                cross join jsonb_to_recordset(cast(:rows as jsonb)) as x(id uuid, lesson_order int, title text,
                    estimated_minutes int, learning_goal text, technical_keywords jsonb)
                where m.id = :module
                """).param("module", module).param("rows", rows.toString()).update();
        jdbc.sql("update modules set raw_lessons_plan_output = cast(:raw as jsonb), updated_at = current_timestamp where id = :id")
                .param("id", module).param("raw", field(result, "raw").toString()).update();
        return ids;
    }

    public void saveLessonContent(UUID lesson, JsonNode result) {
        jdbc.sql("""
                update lessons set content_mdx = :content, estimated_minutes = :minutes,
                  key_takeaways = cast(:takeaways as jsonb), raw_content_output = cast(:raw as jsonb),
                  updated_at = current_timestamp where id = :id
                """).param("id", lesson).param("content", required(result, "contentMdx"))
                .param("minutes", field(result, "estimatedMinutes").asInt())
                .param("takeaways", array(result, "keyTakeaways").toString())
                .param("raw", field(result, "raw").toString()).update();
        // Attempts on another set of questions prove nothing: they go with the replaced quiz.
        jdbc.sql("delete from quizzes where lesson_id = :id").param("id", lesson).update();
        insertQuiz("""
                select c.id, 'lesson'::quiz_scope, null::uuid, l.id, l.title, l.learning_goal
                from lessons l join modules m on m.id = l.module_id join courses c on c.id = m.course_id where l.id = :target
                """, lesson, field(result, "quiz"), null);
    }

    /** Stores the quiz of a module or the final quiz of a course. */
    public void saveQuiz(Kind kind, UUID target, JsonNode result) {
        insertQuiz(kind == Kind.module_quiz ? """
                select m.course_id, 'module'::quiz_scope, m.id, null::uuid, m.title, m.description from modules m where m.id = :target
                """ : """
                select c.id, 'course'::quiz_scope, null::uuid, null::uuid, c.title, c.synopsis from courses c where c.id = :target
                """, target, field(result, "quiz"), orNull(field(result, "raw")));
    }

    private void insertQuiz(String source, UUID target, JsonNode quiz, JsonNode raw) {
        var questions = array(quiz, "questions");
        requireCorrectable(questions);
        jdbc.sql("insert into quizzes(course_id, scope, module_id, lesson_id, title, objective, questions, raw_ai_output) "
                        + "select s.*, cast(:questions as jsonb), cast(:raw as jsonb) from (" + source + ") s")
                .param("target", target).param("questions", questions.toString())
                .param("raw", raw == null ? null : raw.toString()).update();
    }

    /** The server corrects the attempts, so each question needs known options and at least one right answer. */
    private static void requireCorrectable(JsonNode questions) {
        var orders = new HashSet<Integer>();
        for (var question : questions) {
            var options = array(question, "options").valueStream().map(option -> value(option, "id")).toList();
            var answers = strings(array(question, "answer"));
            if (!orders.add(field(question, "order").asInt()) || value(question, "question").isBlank()
                    || options.contains("") || new HashSet<>(options).size() != options.size()
                    || answers.isEmpty() || !options.containsAll(answers)) {
                throw new IllegalArgumentException("invalid generated quiz");
            }
        }
        if (orders.isEmpty()) {
            throw new IllegalArgumentException("worker did not produce quiz questions");
        }
    }
    public void updateStatus(UUID request, CourseStatus state) {
        jdbc.sql("""
                update courses set status = cast(:state as course_generation_status), updated_at = current_timestamp
                where request_id = :request and status <> cast(:state as course_generation_status)
                """).param("request", request).param("state", state.name()).update();
    }

    private static String required(JsonNode object, String field) {
        String value = value(object, field);
        if (value.isBlank()) {
            throw new IllegalArgumentException("missing generated " + field);
        }
        return value;
    }
}
