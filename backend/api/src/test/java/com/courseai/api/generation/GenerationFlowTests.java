package com.courseai.api.generation;

import com.courseai.api.generation.repository.DispatchRepository;
import com.courseai.api.generation.service.GenerationExecution;
import com.courseai.api.generation.service.GenerationQueryService;
import com.courseai.api.generation.service.GenerationService;
import com.courseai.api.generation.service.GenerationTrackingService;

import java.util.Arrays;
import java.util.List;
import java.util.UUID;
import java.util.stream.Collectors;
import java.util.stream.IntStream;

import com.courseai.api.catalog.model.CatalogModels.CourseStatus;
import com.courseai.api.common.http.ApiException;
import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.http.MediaType;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.context.DynamicPropertyRegistry;
import org.springframework.test.context.DynamicPropertySource;
import org.springframework.test.web.servlet.setup.MockMvcBuilders;
import org.springframework.web.context.WebApplicationContext;
import org.testcontainers.postgresql.PostgreSQLContainer;
import org.testcontainers.utility.DockerImageName;
import tools.jackson.core.JacksonException;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

import static com.courseai.api.generation.model.GenerationModels.*;
import static org.assertj.core.api.Assertions.*;
import static org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.jwt;
import static org.springframework.security.test.web.servlet.setup.SecurityMockMvcConfigurers.springSecurity;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

@SpringBootTest
@ActiveProfiles("test")
class GenerationFlowTests {

    private static PostgreSQLContainer postgres;

    @DynamicPropertySource
    static void database(DynamicPropertyRegistry properties) {
        String jdbc = System.getProperty("courseai.test.jdbc");
        if (jdbc != null) {
            properties.add("spring.datasource.url", () -> jdbc);
            properties.add("spring.datasource.username", () -> "course_test");
            properties.add("spring.datasource.password", () -> "");
            return;
        }
        postgres = new PostgreSQLContainer(DockerImageName.parse("postgres:18.3"));
        postgres.start();
        properties.add("spring.datasource.url", postgres::getJdbcUrl);
        properties.add("spring.datasource.username", postgres::getUsername);
        properties.add("spring.datasource.password", postgres::getPassword);
    }

    @AfterAll
    static void stopDatabase() {
        if (postgres != null) {
            postgres.stop();
        }
    }

    @Autowired private GenerationService commands;
    @Autowired private GenerationQueryService queries;
    @Autowired private GenerationTrackingService tracking;
    @Autowired private DispatchRepository dispatch;
    @Autowired private GenerationExecution execution;
    @Autowired private JdbcClient jdbc;
    @Autowired private JsonMapper json;
    @Autowired private WebApplicationContext web;

    @Test
    void mvcGenerationStatusRequiresTheOwningPrincipal() throws Exception {
        String owner = "mvc-owner-" + UUID.randomUUID();
        var id = commands.start(owner, new Start("Apprendre Java"), "").requestId();
        var mvc = MockMvcBuilders.webAppContextSetup(web).apply(springSecurity()).build();

        mvc.perform(get("/api/generations/{id}/status", id)).andExpect(status().isUnauthorized());
        mvc.perform(get("/api/generations/{id}/status", id).with(jwt().jwt(token -> token.subject("other-owner"))))
                .andExpect(status().isNotFound()).andExpect(jsonPath("$.code").value("generation_request_not_found"));
        mvc.perform(get("/api/generations/{id}/status", id).with(jwt().jwt(token -> token.subject(owner))))
                .andExpect(status().isOk()).andExpect(jsonPath("$.requestId").value(id.toString()))
                .andExpect(jsonPath("$.requirements.version").value(1));
    }

    @Test
    void nullListElementsAreRejectedAsBadRequests() throws Exception {
        String owner = "null-elements-" + UUID.randomUUID();
        var id = commands.start(owner, new Start("Apprendre Java"), "").requestId();
        var mvc = MockMvcBuilders.webAppContextSetup(web).apply(springSecurity()).build();
        var user = jwt().jwt(token -> token.subject(owner));

        mvc.perform(post("/api/generations/{id}/requirements/answers", id).with(user)
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"requirementsVersion\":1,\"answers\":[null]}"))
                .andExpect(status().isBadRequest()).andExpect(jsonPath("$.code").value("bad_request"))
                .andExpect(jsonPath("$.message").value("invalid request")).andExpect(jsonPath("$.detail").doesNotExist());
        mvc.perform(post("/api/generations/{id}/retry-failed", id).with(user)
                        .contentType(MediaType.APPLICATION_JSON).content("{\"operations\":[null]}"))
                .andExpect(status().isBadRequest());
    }

    @Test
    void frameworkErrorsUseTheContractErrorBody() throws Exception {
        var mvc = MockMvcBuilders.webAppContextSetup(web).apply(springSecurity()).build();
        var user = jwt().jwt(token -> token.subject("framework-errors"));

        mvc.perform(post("/api/generations").with(user).contentType(MediaType.APPLICATION_JSON).content("{not json"))
                .andExpect(status().isBadRequest()).andExpect(jsonPath("$.code").value("bad_request"))
                .andExpect(jsonPath("$.message").value("invalid request"));
        mvc.perform(get("/api/generations/not-a-uuid/status").with(user))
                .andExpect(status().isBadRequest()).andExpect(jsonPath("$.code").value("bad_request"));
        mvc.perform(post("/api/generations").with(user).contentType(MediaType.TEXT_PLAIN).content("x"))
                .andExpect(status().isUnsupportedMediaType())
                .andExpect(jsonPath("$.code").value("unsupported_media_type"))
                .andExpect(jsonPath("$.message").isNotEmpty()).andExpect(jsonPath("$.detail").doesNotExist());
    }

    @Test
    void theConfiguredMapperRefusesNumbersForEnums() {
        assertThat(json.readValue("\"brief_finalize\"", Kind.class)).isEqualTo(Kind.brief_finalize);
        for (var value : new String[] {"0", "\"0\"", "\"LESSON_PLAN\""}) {
            assertThatThrownBy(() -> json.readValue(value, Kind.class)).isInstanceOf(JacksonException.class);
        }
    }

    @Test
    void enumsMatchTheDatabaseVocabulary() {
        assertThat(names(Kind.values())).containsExactlyInAnyOrder(databaseEnum("generation_job_kind"));
        assertThat(names(JobStatus.values())).containsExactlyInAnyOrder(databaseEnum("generation_job_status"));
        assertThat(names(PipelineStatus.values())).containsExactlyInAnyOrder(databaseEnum("generation_pipeline_status"));
        assertThat(names(CourseStatus.values())).containsExactlyInAnyOrder(databaseEnum("course_generation_status"));
        // This column is text with a CHECK constraint.
        assertThat(names(RequirementsStatus.values())).containsExactlyInAnyOrder(jdbc.sql("""
                select m[1] from pg_constraint c, regexp_matches(pg_get_constraintdef(c.oid), '''([a-z_]+)''', 'g') m
                where c.conname = 'requirements_sessions_status_check'
                """).query(String.class).list().toArray(String[]::new));
    }

    private static final String COMPLETE_BRIEF = """
            {"decision":"ready_for_confirmation","promptVersion":"test","draftBrief":{
               "title":"Linux","synopsis":"Les bases","subject":"Linux","currentLevel":"beginner",
               "targetLevel":"intermediate","goals":["Utiliser Linux"],"language":"fr",
               "learner":{"audience":"Développeurs","priorExperience":[]},
               "scope":{"includedTopics":["ls"],"depth":"practical"},
               "assessment":{"successCriteria":["Naviguer dans le terminal"]}},
               "deductions":[{"fieldPath":"currentLevel","source":"clarification","confidence":"high","reason":"réponse"},
                 {"fieldPath":"targetLevel","source":"inferred","confidence":"low","reason":"prompt"}],
               "assumptions":[{"field":"targetLevel","value":"intermediate","reason":"prompt","acceptedByUser":false}],
               "conflicts":[],"questionnaire":null,"raw":{}}
            """;
    private static final String QUESTIONS = """
            {"decision":"ask_questions","promptVersion":"test","draftBrief":{"title":"Linux"},"deductions":[],
              "assumptions":[],"conflicts":[],"questionnaire":{"questions":[
                {"id":"level","targetFields":["currentLevel"],"type":"single_choice","question":"Ton niveau ?","required":true,
                 "options":[{"value":"beginner","label":"Débutant"},{"value":"advanced","label":"Avancé"}],"maxAnswers":1},
                {"id":"target","targetFields":["targetLevel"],"type":"single_choice","question":"Ton but ?","required":false,
                 "options":[{"value":"intermediate","label":"À l'aise"},{"value":"expert","label":"Expert"}],"maxAnswers":1},
                {"id":"work","targetFields":["learner.context"],"type":"boolean","question":"Au travail ?","required":true},
                {"id":"tasks","targetFields":["learner.context"],"type":"multi_choice","question":"Quelles tâches ?",
                 "required":true,"dependsOn":{"questionId":"work","allowedValues":["true"]},"maxAnswers":2,
                 "options":[{"value":"servers","label":"Serveurs"},{"value":"scripts","label":"Scripts"},
                   {"value":"none","label":"Aucune"}]}]},"raw":{}}
            """;

    @Test
    void commitsWorkerResultsOnceAndBuildsTheCourseThroughVersionedConfirmation() {
        String owner = "generation-flow-" + UUID.randomUUID();
        var started = commands.start(owner, new Start("Apprendre Linux"), "request-key");
        var request = started.requestId();
        assertThat(commands.start(owner, new Start("Apprendre Linux"), "request-key").jobId()).isEqualTo(started.jobId());
        assertThatThrownBy(() -> queries.status("different-owner", request)).isInstanceOf(ApiException.class);
        assertThatThrownBy(() -> commands.start(owner, new Start("Autre demande"), "request-key")).isInstanceOf(ApiException.class);

        var analysis = reserve(started.jobId());
        assertThat(analysis.command().input().path("initialUserPrompt").asString()).isEqualTo("Apprendre Linux");
        var policy = analysis.command().input().path("policy");
        assertThat(policy.path("maxRootQuestions").asInt()).isEqualTo(8);
        assertThat(policy.path("maxQuestions").asInt()).isEqualTo(16);
        assertThat(policy.path("maxDependencyDepth").asInt()).isEqualTo(2);
        var question = successful(analysis, QUESTIONS);
        execution.apply(question);
        execution.apply(question);
        var status = queries.status(owner, request);
        assertThat(status.actionRequired().type()).isEqualTo("submit_requirements_answers");
        assertThat(status.requirements().version()).isEqualTo(2);
        assertThat(status.requirements().questionnaire().questions().size()).isEqualTo(4);
        assertThat(phase(owner, request, "brief_questionnaire")).isEqualTo("awaiting_clarification");

        var answers = new Answers(2, List.of(choice("level", "beginner"), new Answer("work", null, true),
                choice("tasks", "servers", "scripts")));
        var next = commands.submit(owner, request, answers);
        assertThat(commands.submit(owner, request, answers).jobId()).isEqualTo(next.jobId());
        assertThatThrownBy(() -> commands.submit(owner, request, new Answers(2, List.of(choice("level", "advanced"),
                new Answer("work", null, false))))).isInstanceOf(ApiException.class);
        assertThat(queries.status(owner, request).requirements().status()).isEqualTo(RequirementsStatus.finalizing);
        var finalize = reserve(next.jobId());
        assertThat(finalize.command().kind()).isEqualTo(Kind.brief_finalize);
        assertThat(finalize.command().input().path("answers").size()).isEqualTo(3);
        assertThat(finalize.command().input().path("questionnaire").path("questions").size()).isEqualTo(4);
        execution.apply(successful(finalize, COMPLETE_BRIEF));

        int version = queries.status(owner, request).requirements().version();
        assertThat(phase(owner, request, "brief_finalize")).isEqualTo("awaiting_clarification");
        assertThatThrownBy(() -> commands.confirm(owner, request, new Confirmation(version - 1, null)))
                .isInstanceOf(ApiException.class);
        assertThatThrownBy(() -> commands.confirm(owner, request, new Confirmation(version,
                List.of(new BriefOverride("title", json.readTree("\"Autre\"")))))).isInstanceOf(ApiException.class);
        var confirmation = new Confirmation(version, List.of(new BriefOverride("targetLevel", json.readTree("\"advanced\""))));
        var architecture = commands.confirm(owner, request, confirmation);
        assertThat(commands.confirm(owner, request, confirmation).jobId()).isEqualTo(architecture.jobId());
        assertThat(tracking.snapshot(owner, request).path("title").asString()).isEqualTo("Linux");
        var confirmed = queries.status(owner, request).confirmedBrief();
        assertThat(confirmed.path("currentLevel").asString()).isEqualTo("beginner");
        assertThat(confirmed.path("targetLevel").asString()).isEqualTo("advanced");
        assertThat(confirmed.path("version").asInt()).isEqualTo(2);
        assertThat(confirmed.path("confirmedAt").asString()).isNotBlank();
        assertThat(confirmed.path("resolution").path("confirmedByUser").asBoolean()).isTrue();
        assertThat(confirmed.path("resolution").path("assumptions").size()).as("corrected assumption").isZero();
        assertThat(confirmed.path("resolution").path("evidence").valueStream()
                .map(entry -> entry.path("fieldPath").asString() + ":" + entry.path("source").asString()))
                .containsExactly("currentLevel:clarification", "targetLevel:user_edit");
        var architectureCommand = reserve(architecture.jobId());
        var sentBrief = architectureCommand.command().input().path("brief");
        assertThat(sentBrief.path("resolution").path("confirmedByUser").asBoolean()).isTrue();
        assertThat(sentBrief.path("targetLevel").asString()).isEqualTo("advanced");
        execution.apply(successful(architectureCommand, architecture("Terminal")));

        var plan = reserve(currentJobs(owner, request, Kind.lesson_plan).getFirst());
        assertThat(plan.command().input().path("course").path("learner").path("audience").asString()).isEqualTo("Développeurs");
        assertThat(plan.command().input().path("modules").get(0).path("title").asString()).isEqualTo("Terminal");
        execution.apply(successful(plan, lessonPlan("ls")));
        var lesson = reserve(currentJobs(owner, request, Kind.lesson_content).getFirst());
        var lessonInput = lesson.command().input();
        assertThat(lessonInput.path("catalog").path("version").asInt()).isEqualTo(1);
        assertThat(lessonInput.path("questionRange").path("min").asInt()).isEqualTo(3);
        assertThat(lessonInput.path("course").path("successCriteria").get(0).asString()).isEqualTo("Naviguer dans le terminal");
        execution.apply(successful(lesson, lessonContent()));

        assertThat(queries.status(owner, request).contentComplete()).isFalse();
        var moduleQuiz = reserve(currentJobs(owner, request, Kind.module_quiz).getFirst());
        var quizLesson = moduleQuiz.command().input().path("modules").get(0).path("lessons").get(0);
        assertThat(quizLesson.path("keyTakeaways").get(0).asString()).isEqualTo("ls liste");
        assertThat(moduleQuiz.command().input().path("questionRange").path("max").asInt()).isEqualTo(12);
        execution.apply(successful(moduleQuiz, quiz(quizLesson.path("id").asString())));
        var courseQuiz = reserve(currentJobs(owner, request, Kind.course_quiz).getFirst());
        assertThat(courseQuiz.command().input().path("questionRange").path("max").asInt()).isEqualTo(30);
        assertThat(courseQuiz.command().input().path("modules").size()).isEqualTo(1);
        execution.apply(successful(courseQuiz, quiz(quizLesson.path("id").asString())));

        assertThat(queries.status(owner, request).pipelineStatus()).isEqualTo(PipelineStatus.completed);
        var course = json.<JsonNode>valueToTree(queries.result(owner, request).course());
        assertThat(course.path("estimatedMinutes").asInt()).as("the written lesson replaces the plan").isEqualTo(12);
        assertThat(course.findValue("lessons").get(0).path("content").asString()).isEqualTo("# Lister les fichiers");
        assertThat(course.toString()).doesNotContain("ls liste les fichiers");
        assertThat(tracking.snapshot(owner, request).path("contentComplete").asBoolean()).isTrue();
        assertThat(tracking.snapshot(owner, request).path("phases").valueStream().filter(p -> !p.path("kind").asString()
                .equals("finalize_course")).map(p -> p.path("status").asString())).containsOnly("completed");
        assertThat(tracking.events(owner, request, 0, 10).items()).isNotEmpty();
        assertThat(jdbc.sql("""
                select count(*) from generation_result_inbox i join generation_jobs j on j.id = i.job_id
                where j.request_id = :request
                """).param("request", request).query(Long.class).single()).isEqualTo(7L);
    }

    @Test
    void answersFollowTheQuestionnaire() {
        String owner = "generation-answers-" + UUID.randomUUID();
        var started = commands.start(owner, new Start("Apprendre Linux"), "");
        var request = started.requestId();
        execution.apply(successful(reserve(started.jobId()), QUESTIONS));
        var level = choice("level", "advanced");
        var yes = new Answer("work", null, true);
        var no = new Answer("work", null, false);

        refused(owner, request, "a required answer is missing", level);
        refused(owner, request, "a visible child is required", level, yes);
        refused(owner, request, "a hidden child cannot be answered", level, no, choice("tasks", "servers"));
        refused(owner, request, "a neutral option excludes the others", level, yes, choice("tasks", "servers", "none"));
        refused(owner, request, "an option must exist", choice("level", "guru"), no);
        refused(owner, request, "the type of the answer must match", level, choice("work", "true"));
        refused(owner, request, "a question is answered once", level, level, no);
        refused(owner, request, "the question must exist", level, no, choice("other", "x"));
        refused(owner, request, "the target is below the current level", level, choice("target", "intermediate"), no);
        assertThat(commands.submit(owner, request, new Answers(2, List.of(level, choice("target", "expert"), no))).jobId())
                .isNotNull();
    }

    @Test
    void aFailedFinalizationResumesWithTheSameAnswers() {
        String owner = "generation-finalize-" + UUID.randomUUID();
        var started = commands.start(owner, new Start("Apprendre Linux"), "");
        var request = started.requestId();
        execution.apply(successful(reserve(started.jobId()), QUESTIONS));
        var finalize = reserve(commands.submit(owner, request, new Answers(2, List.of(choice("level", "beginner"),
                new Answer("work", null, false)))).jobId()).command();
        execution.apply(new WorkerResult(2, finalize.jobId(), request, finalize.kind(), finalize.dispatchSeq(),
                ResultStatus.failed, null, "provider_unavailable", false));
        assertThat(queries.status(owner, request).requirements().status()).isEqualTo(RequirementsStatus.failed);

        var resumed = reserve(commands.retry(owner, request).jobId());

        assertThat(resumed.command().kind()).isEqualTo(Kind.brief_finalize);
        assertThat(resumed.command().input().path("answers")).isEqualTo(finalize.input().path("answers"));
        execution.apply(successful(resumed, COMPLETE_BRIEF));
        assertThat(queries.status(owner, request).actionRequired().type()).isEqualTo("confirm_requirements");
    }

    @Test
    void aCancelledRequestIgnoresItsResultAndFreesItsPlace() throws Exception {
        String owner = "generation-cancel-" + UUID.randomUUID();
        var started = commands.start(owner, new Start("Apprendre Linux"), "");
        var request = started.requestId();
        var running = reserve(started.jobId());
        var mvc = MockMvcBuilders.webAppContextSetup(web).apply(springSecurity()).build();
        mvc.perform(post("/api/generations/{id}/requirements/cancel", request)
                .with(jwt().jwt(token -> token.subject("other-owner")))).andExpect(status().isNotFound());
        for (int i = 0; i < 2; i++) {
            mvc.perform(post("/api/generations/{id}/requirements/cancel", request)
                    .with(jwt().jwt(token -> token.subject(owner)))).andExpect(status().isNoContent());
        }

        assertThat(execution.apply(successful(running, COMPLETE_BRIEF))).isEqualTo(GenerationExecution.Outcome.stale);
        var status = queries.status(owner, request);
        assertThat(status.requirements().status()).isEqualTo(RequirementsStatus.cancelled);
        assertThat(status.pipelineStatus()).isEqualTo(PipelineStatus.failed);
        assertThat(status.actionRequired()).isNull();
        assertThatThrownBy(() -> commands.retry(owner, request)).isInstanceOf(ApiException.class);
    }

    @Test
    void aConfirmedRequestCannotBeCancelled() {
        String owner = "generation-confirmed-" + UUID.randomUUID();
        var request = confirmed(owner);
        assertThatThrownBy(() -> commands.cancel(owner, request)).isInstanceOf(ApiException.class);
    }

    @Test
    void trackingFollowsLessonsWrittenBeforeEveryModuleIsPlanned() {
        String owner = "generation-tracking-" + UUID.randomUUID();
        var request = confirmed(owner);
        execution.apply(successful(reserve(currentJobs(owner, request, Kind.architecture).getFirst()),
                architecture("Terminal", "Fichiers")));
        assertThat(phase(owner, request, "lesson_content")).isEqualTo("blocked");

        execution.apply(successful(reserve(currentJobs(owner, request, Kind.lesson_plan).getFirst()), lessonPlan("ls", "cd")));
        assertThat(phase(owner, request, "lesson_content")).isEqualTo("queued");
        var lessons = currentJobs(owner, request, Kind.lesson_content);
        var written = reserve(lessons.getFirst());
        assertThat(phase(owner, request, "lesson_content")).isEqualTo("running");
        execution.apply(successful(written, lessonContent()));
        var failed = reserve(lessons.getLast()).command();
        execution.apply(new WorkerResult(2, failed.jobId(), request, Kind.lesson_content, failed.dispatchSeq(),
                ResultStatus.failed, null, "provider_unavailable", false));

        assertThat(phase(owner, request, "lesson_content")).isEqualTo("failed");
        assertThat(currentJobs(owner, request, Kind.module_quiz)).as("a lesson is still missing").isEmpty();
        var operation = tracking.snapshot(owner, request).path("operations").valueStream()
                .filter(o -> o.path("id").asString().equals(failed.jobId().toString())).findFirst().orElseThrow();
        assertThat(operation.path("retryable").asBoolean()).isTrue();
        var retried = commands.retryOperations(owner, request, List.of(new GenerationService.Operation(
                failed.jobId(), operation.path("operationVersion").asInt())), "").replacements().getFirst();
        execution.apply(successful(reserve(retried.jobId()), lessonContent()));
        assertThat(phase(owner, request, "lesson_content")).as("the other module still has no plan").isEqualTo("blocked");
        assertThat(phase(owner, request, "module_quiz")).as("the first module is written").isEqualTo("queued");
        assertThat(phase(owner, request, "course_quiz")).isEqualTo("blocked");
    }

    @Test
    void retryGeneratesOnlyTheMissingFinalQuiz() {
        String owner = "generation-quiz-retry-" + UUID.randomUUID();
        var request = confirmed(owner);
        execution.apply(successful(reserve(currentJobs(owner, request, Kind.architecture).getFirst()), architecture("Terminal")));
        execution.apply(successful(reserve(currentJobs(owner, request, Kind.lesson_plan).getFirst()), lessonPlan("ls")));
        execution.apply(successful(reserve(currentJobs(owner, request, Kind.lesson_content).getFirst()), lessonContent()));
        var moduleQuiz = reserve(currentJobs(owner, request, Kind.module_quiz).getFirst());
        var broken = successful(moduleQuiz, quiz(null).replace("\"answer\":[\"a\"]", "\"answer\":[\"z\"]"));
        assertThatThrownBy(() -> execution.apply(broken)).as("a quiz that cannot be corrected")
                .isInstanceOf(IllegalArgumentException.class);
        execution.apply(successful(moduleQuiz, quiz(null)));
        var courseQuiz = reserve(currentJobs(owner, request, Kind.course_quiz).getFirst()).command();
        execution.apply(new WorkerResult(2, courseQuiz.jobId(), request, Kind.course_quiz, courseQuiz.dispatchSeq(),
                ResultStatus.failed, null, "provider_unavailable", false));
        assertThat(queries.status(owner, request).pipelineStatus()).isEqualTo(PipelineStatus.partial);

        commands.retry(owner, request);

        assertThat(queries.jobs(owner, request).stream().filter(job -> job.status().active())
                .map(GenerationQueryService.JobView::kind)).containsExactly(Kind.course_quiz);
        execution.apply(successful(reserve(queries.jobs(owner, request).stream().filter(job -> job.status().active())
                .findFirst().orElseThrow().id()), quiz(null)));
        assertThat(queries.status(owner, request).pipelineStatus()).isEqualTo(PipelineStatus.completed);
    }
    @Test
    void aLateResultCannotOverwriteANewerDispatch() {
        String owner = "generation-retry-" + UUID.randomUUID();
        var started = commands.start(owner, new Start("Apprendre Java"), "");
        var attempt = reserve(started.jobId());
        execution.apply(new WorkerResult(2, started.jobId(), started.requestId(), Kind.brief_questionnaire,
                attempt.command().dispatchSeq(), ResultStatus.failed, null, "provider_unavailable", true));
        execution.apply(successful(attempt, """
                {"decision":"out_of_scope","promptVersion":"test","draftBrief":{},"raw":{}}
                """));
        var job = queries.job(owner, started.jobId());
        assertThat(job.status()).isEqualTo(JobStatus.retry_scheduled);
        assertThat(job.attemptCount()).isEqualTo(1);
    }

    @Test
    void aFailureWithoutRetryableIsTerminal() {
        String owner = "generation-failure-" + UUID.randomUUID();
        var started = commands.start(owner, new Start("Apprendre Java"), "");
        var attempt = reserve(started.jobId());
        execution.apply(new WorkerResult(2, started.jobId(), started.requestId(), Kind.brief_questionnaire,
                attempt.command().dispatchSeq(), ResultStatus.failed, null, "provider_unavailable", null));
        var job = queries.job(owner, started.jobId());
        assertThat(job.status()).isEqualTo(JobStatus.failed);
        assertThat(job.attemptCount()).isEqualTo(1);
    }

    private UUID confirmed(String owner) {
        var started = commands.start(owner, new Start("Apprendre Linux"), "");
        execution.apply(successful(reserve(started.jobId()), COMPLETE_BRIEF));
        int version = queries.status(owner, started.requestId()).requirements().version();
        commands.confirm(owner, started.requestId(), new Confirmation(version, null));
        return started.requestId();
    }

    private void refused(String owner, UUID request, String reason, Answer... answers) {
        assertThatThrownBy(() -> commands.submit(owner, request, new Answers(2, List.of(answers))))
                .as(reason).isInstanceOf(ApiException.class);
    }

    private static Answer choice(String question, String... values) {
        return new Answer(question, List.of(values), null);
    }

    private static String architecture(String... modules) {
        var items = IntStream.range(0, modules.length).mapToObj(i -> """
                {"order":%d,"title":"%s","description":"Commandes","keyLearningPoints":[]}""".formatted(i + 1, modules[i]));
        return """
                {"course":{"language":"fr","title":"Linux","synopsis":"Les bases","currentLevel":"beginner",
                   "targetLevel":"intermediate","modules":[%s]},"raw":{}}
                """.formatted(items.collect(Collectors.joining(",")));
    }

    private static String lessonPlan(String... lessons) {
        var items = IntStream.range(0, lessons.length).mapToObj(i -> """
                {"order":%d,"title":"%s","estimatedMinutes":10,"learningGoal":"Comprendre %2$s"}""".formatted(i + 1, lessons[i]));
        return "{\"lessons\":[" + items.collect(Collectors.joining(",")) + "],\"raw\":{}}";
    }

    private static String lessonContent() {
        return """
                {"contentMdx":"# Lister les fichiers","estimatedMinutes":12,"keyTakeaways":["ls liste"],
                   "quiz":{"questions":[%s]},"raw":{}}
                """.formatted(question(null));
    }

    private static String quiz(String sourceLesson) {
        return "{\"quiz\":{\"questions\":[" + question(sourceLesson) + "]},\"raw\":{}}";
    }

    private static String question(String sourceLesson) {
        return """
                {"order":1,"type":"single_choice","question":"Que fait ls ?","options":[{"id":"a","text":"Lister"},
                 {"id":"b","text":"Supprimer"}],"answer":["a"],"explanation":"ls liste les fichiers","sourceLessonId":%s}
                """.formatted(sourceLesson == null ? "null" : "\"" + sourceLesson + "\"");
    }

    private String phase(String owner, UUID request, String kind) {
        return tracking.snapshot(owner, request).path("phases").valueStream()
                .filter(phase -> phase.path("kind").asString().equals(kind))
                .findFirst().orElseThrow().path("status").asString();
    }
    private List<UUID> currentJobs(String owner, UUID request, Kind kind) {
        return queries.jobs(owner, request).stream().filter(job -> job.isCurrent() && job.kind() == kind)
                .map(GenerationQueryService.JobView::id).toList();
    }

    private String[] databaseEnum(String type) {
        return jdbc.sql("select unnest(enum_range(null::" + type + "))::text").query(String.class).list()
                .toArray(String[]::new);
    }

    private static String[] names(Enum<?>[] values) {
        return Arrays.stream(values).map(Enum::name).toArray(String[]::new);
    }

    private GenerationExecution.Reservation reserve(UUID jobId) {
        var candidate = dispatch.pending(100).stream().filter(c -> c.job().equals(jobId)).findFirst().orElseThrow();
        var reservation = execution.reserve(candidate);
        assertThat(reservation).isNotNull();
        WorkerJsonNames.assertDeclaredByTheWorker(reservation.command().input());
        dispatch.markPublished(candidate, reservation.token());
        return reservation;
    }

    private WorkerResult successful(GenerationExecution.Reservation reservation, String output) {
        var command = reservation.command();
        JsonNode payload = json.readTree(output);
        WorkerJsonNames.assertDeclaredByTheWorker(payload);
        return new WorkerResult(2, command.jobId(), command.requestId(), command.kind(), command.dispatchSeq(),
                ResultStatus.success, payload, null, false);
    }
}
