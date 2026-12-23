package com.courseai.api.generation;

import com.courseai.api.generation.repository.DispatchRepository;
import com.courseai.api.generation.service.GenerationExecution;
import com.courseai.api.generation.service.GenerationQueryService;
import com.courseai.api.generation.service.GenerationService;
import com.courseai.api.generation.service.GenerationTrackingService;

import java.util.Arrays;
import java.util.UUID;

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
                        .content("{\"roundId\":\"" + id + "\",\"requirementsVersion\":1,\"answers\":[null]}"))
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
        assertThat(json.readValue("\"analysis\"", Kind.class)).isEqualTo(Kind.analysis);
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
        var question = successful(analysis, """
                {"decision":"ask_questions","promptVersion":"test","update":{"draftBrief":{"title":"Linux"},
                  "missingRequiredFields":["currentLevel"],"assumptions":[],"conflicts":[]},
                  "questionnaire":{"version":1,"promptVersion":"test","rawOutput":"e30=","questions":[{
                     "id":"level","targetFields":["currentLevel"],"type":"single_choice","question":"Ton niveau ?",
                     "required":true,"options":[{"value":"beginner","label":"Débutant"}],"maxAnswers":1}]},"raw":{}}
                """);
        execution.apply(question);
        execution.apply(question);
        var status = queries.status(owner, request);
        assertThat(status.actionRequired().type()).isEqualTo("submit_answers");
        assertThat(status.requirements().version()).isEqualTo(2);
        var round = UUID.fromString(status.actionRequired().roundId());
        var next = commands.submit(owner, request, new Answers(round, 2,
                java.util.List.of(new Answer("level", java.util.List.of("beginner"), null, null, null, null))));
        execution.apply(successful(reserve(next.jobId()), """
                {"decision":"ready_for_confirmation","promptVersion":"test",
                   "proposedChanges":[{"fieldPath":"currentLevel","source":"clarification",
                     "confidence":"high","status":"known"}],"update":{"draftBrief":{
                   "title":"Linux","synopsis":"Les bases","subject":"Linux","currentLevel":"beginner",
                   "targetLevel":"intermediate","goals":["Utiliser Linux"],"language":"fr"},
                   "missingRequiredFields":[],"assumptions":[],"conflicts":[]},"raw":{}}
                """));
        int version = queries.status(owner, request).requirements().version();
        assertThatThrownBy(() -> commands.confirm(owner, request, new Confirmation(version - 1)))
                .isInstanceOf(ApiException.class);
        var architecture = commands.confirm(owner, request, new Confirmation(version));
        assertThat(commands.confirm(owner, request, new Confirmation(version)).jobId()).isEqualTo(architecture.jobId());
        assertThat(tracking.snapshot(owner, request).path("title").asString()).isEqualTo("Linux");
        var confirmed = queries.status(owner, request).confirmedBrief();
        assertThat(confirmed.path("currentLevel").asString()).isEqualTo("beginner");
        assertThat(confirmed.path("version").asInt()).isEqualTo(2);
        assertThat(confirmed.path("confirmedAt").asString()).isNotBlank();
        assertThat(confirmed.path("resolution").path("confirmedByUser").asBoolean()).isTrue();
        var evidence = confirmed.path("resolution").path("evidence");
        assertThat(evidence.size()).isEqualTo(1);
        assertThat(evidence.get(0).path("fieldPath").asString()).isEqualTo("currentLevel");
        assertThat(evidence.get(0).path("confirmed").asBoolean()).isTrue();
        var architectureCommand = reserve(architecture.jobId());
        var sentBrief = architectureCommand.command().input().path("brief");
        assertThat(sentBrief.path("resolution").path("confirmedByUser").asBoolean()).isTrue();
        assertThat(sentBrief.path("targetLevel").asString()).isEqualTo("intermediate");
        execution.apply(successful(architectureCommand, """
                {"course":{"language":"fr","title":"Linux","synopsis":"Les bases","currentLevel":"beginner",
                   "targetLevel":"intermediate","modules":[{"order":1,"title":"Terminal","description":"Commandes"}]},"raw":{}}
                """));
        var plan = dispatch.pending(100).stream().filter(c -> c.request().equals(request)).findFirst().orElseThrow();
        execution.apply(successful(reserve(plan.job()), """
                {"lessons":[{"order":1,"title":"ls","type":"theory","estimatedDurationMinutes":10,
                   "learningGoal":"Lister les fichiers","requiresDiagram":false}],"raw":{}}
                """));
        var lesson = dispatch.pending(100).stream().filter(c -> c.request().equals(request)).findFirst().orElseThrow();
        execution.apply(successful(reserve(lesson.job()), """
                {"contentMarkdown":"# Lister les fichiers","raw":{},"exercises":[],"quizzes":[{
                   "type":"single_choice","difficulty":"beginner","title":"Quiz","objective":"Verifier","questions":[{"order":1,
                     "type":"single_choice","question":"Que fait ls ?","options":[{"order":1,"text":"Lister"}],
                     "answer":{"answer":"Lister","answers":[]},"correction":"ls liste"}]}]}
                """));

        assertThat(queries.status(owner, request).pipelineStatus()).isEqualTo(PipelineStatus.completed);
        var course = json.<JsonNode>valueToTree(queries.result(owner, request).course());
        assertThat(course.findValue("quizzes").get(0).path("questions").get(0).path("question").asString())
                .isEqualTo("Que fait ls ?");
        assertThat(tracking.snapshot(owner, request).path("contentComplete").asBoolean()).isTrue();
        assertThat(tracking.events(owner, request, 0, 10).items()).isNotEmpty();
        assertThat(jdbc.sql("""
                select count(*) from generation_result_inbox i join generation_jobs j on j.id = i.job_id
                where j.request_id = :request
                """).param("request", request).query(Long.class).single()).isEqualTo(5L);
    }

    @Test
    void trackingFollowsLessonsWrittenBeforeEveryModuleIsPlanned() {
        String owner = "generation-tracking-" + UUID.randomUUID();
        var started = commands.start(owner, new Start("Apprendre Linux"), "");
        var request = started.requestId();
        execution.apply(successful(reserve(started.jobId()), """
                {"decision":"ready_for_confirmation","promptVersion":"test","update":{"draftBrief":{
                   "title":"Linux","synopsis":"Les bases","subject":"Linux","currentLevel":"beginner",
                   "targetLevel":"intermediate","goals":["Utiliser Linux"],"language":"fr"},
                   "missingRequiredFields":[],"assumptions":[],"conflicts":[]},"raw":{}}
                """));
        int version = queries.status(owner, request).requirements().version();
        execution.apply(successful(reserve(commands.confirm(owner, request, new Confirmation(version)).jobId()), """
                {"course":{"language":"fr","title":"Linux","synopsis":"Les bases","currentLevel":"beginner",
                   "targetLevel":"intermediate","modules":[{"order":1,"title":"Terminal","description":"Commandes"},
                     {"order":2,"title":"Fichiers","description":"Droits"}]},"raw":{}}
                """));
        assertThat(lessonContentPhase(owner, request)).isEqualTo("blocked");

        execution.apply(successful(reserve(currentJobs(owner, request, Kind.lesson_plan).getFirst()), """
                {"lessons":[{"order":2,"title":"cd","type":"theory","estimatedDurationMinutes":10,
                   "learningGoal":"Changer de dossier","requiresDiagram":false},
                  {"order":1,"title":"ls","type":"theory","estimatedDurationMinutes":10,
                   "learningGoal":"Lister les fichiers","requiresDiagram":false}],"raw":{}}
                """));
        assertThat(lessonContentPhase(owner, request)).isEqualTo("queued");
        var lessons = currentJobs(owner, request, Kind.lesson_content);
        var written = reserve(lessons.getFirst());
        assertThat(lessonContentPhase(owner, request)).isEqualTo("running");
        execution.apply(successful(written, """
                {"contentMarkdown":"# Terminal","raw":{},"exercises":[],"quizzes":[]}
                """));
        var failed = reserve(lessons.getLast()).command();
        execution.apply(new WorkerResult(2, failed.jobId(), request, Kind.lesson_content, failed.dispatchSeq(),
                ResultStatus.failed, null, "provider_unavailable", false));

        assertThat(lessonContentPhase(owner, request)).isEqualTo("failed");
        var operation = tracking.snapshot(owner, request).path("operations").valueStream()
                .filter(o -> o.path("id").asString().equals(failed.jobId().toString())).findFirst().orElseThrow();
        assertThat(operation.path("retryable").asBoolean()).isTrue();
        var retried = commands.retryOperations(owner, request, java.util.List.of(new GenerationService.Operation(
                failed.jobId(), operation.path("operationVersion").asInt())), "").replacements().getFirst();
        execution.apply(successful(reserve(retried.jobId()), """
                {"contentMarkdown":"# Terminal","raw":{},"exercises":[],"quizzes":[]}
                """));
        assertThat(lessonContentPhase(owner, request)).as("the other module still has no plan").isEqualTo("blocked");
    }

    @Test
    void aLateResultCannotOverwriteANewerDispatch() {
        String owner = "generation-retry-" + UUID.randomUUID();
        var started = commands.start(owner, new Start("Apprendre Java"), "");
        var attempt = reserve(started.jobId());
        execution.apply(new WorkerResult(2, started.jobId(), started.requestId(), Kind.analysis,
                attempt.command().dispatchSeq(), ResultStatus.failed, null, "provider_unavailable", true));
        execution.apply(successful(attempt, """
                {"decision":"out_of_scope","promptVersion":"test","update":{},"raw":{}}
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
        execution.apply(new WorkerResult(2, started.jobId(), started.requestId(), Kind.analysis,
                attempt.command().dispatchSeq(), ResultStatus.failed, null, "provider_unavailable", null));
        var job = queries.job(owner, started.jobId());
        assertThat(job.status()).isEqualTo(JobStatus.failed);
        assertThat(job.attemptCount()).isEqualTo(1);
    }

    private String lessonContentPhase(String owner, UUID request) {
        return tracking.snapshot(owner, request).path("phases").valueStream()
                .filter(phase -> phase.path("kind").asString().equals("lesson_content"))
                .findFirst().orElseThrow().path("status").asString();
    }

    private java.util.List<UUID> currentJobs(String owner, UUID request, Kind kind) {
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
