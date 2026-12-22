package com.courseai.api.generation;

import com.courseai.api.generation.repository.DispatchRepository;
import com.courseai.api.generation.service.GenerationExecution;
import com.courseai.api.generation.service.GenerationQueryService;
import com.courseai.api.generation.service.GenerationService;
import com.courseai.api.generation.service.GenerationTrackingService;

import java.util.UUID;

import com.courseai.api.common.http.ApiException;
import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.context.DynamicPropertyRegistry;
import org.springframework.test.context.DynamicPropertySource;
import org.springframework.test.web.servlet.setup.MockMvcBuilders;
import org.springframework.web.context.WebApplicationContext;
import org.testcontainers.postgresql.PostgreSQLContainer;
import org.testcontainers.utility.DockerImageName;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

import static com.courseai.api.generation.model.GenerationModels.*;
import static org.assertj.core.api.Assertions.*;
import static org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.jwt;
import static org.springframework.security.test.web.servlet.setup.SecurityMockMvcConfigurers.springSecurity;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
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
    void commitsWorkerResultsOnceAndBuildsTheCourseThroughVersionedConfirmation() {
        String owner = "generation-flow-" + UUID.randomUUID();
        var started = commands.start(owner, new Start("Apprendre Linux"), "request-key");
        var request = started.requestId();
        assertThat(commands.start(owner, new Start("Apprendre Linux"), "request-key").jobId()).isEqualTo(started.jobId());
        assertThatThrownBy(() -> queries.status("different-owner", request)).isInstanceOf(ApiException.class);
        assertThatThrownBy(() -> commands.start(owner, new Start("Autre demande"), "request-key")).isInstanceOf(ApiException.class);

        var analysis = reserve(started.jobId());
        assertThat(analysis.command().input().path("InitialUserPrompt").asString()).isEqualTo("Apprendre Linux");
        var question = successful(analysis, """
                {"Decision":"ask_questions","PromptVersion":"test","Update":{"DraftBrief":{"Title":"Linux"},
                  "MissingRequiredFields":["currentLevel"],"Assumptions":[],"Conflicts":[]},
                  "Questionnaire":{"Version":1,"PromptVersion":"test","RawOutput":"e30=","Questions":[{
                     "ID":"level","TargetFields":["currentLevel"],"Type":"single_choice","Question":"Ton niveau ?",
                     "Required":true,"Options":[{"Value":"beginner","Label":"Débutant"}],"MaxAnswers":1}]},"Raw":{}}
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
                {"Decision":"ready_for_confirmation","PromptVersion":"test",
                   "ProposedChanges":[{"FieldPath":"currentLevel","Source":"clarification",
                     "Confidence":"high","Status":"known"}],"Update":{"DraftBrief":{
                   "Title":"Linux","Synopsis":"Les bases","Subject":"Linux","CurrentLevel":"beginner",
                   "TargetLevel":"intermediate","Goals":["Utiliser Linux"],"Language":"fr"},
                   "MissingRequiredFields":[],"Assumptions":[],"Conflicts":[]},"Raw":{}}
                """));
        int version = queries.status(owner, request).requirements().version();
        assertThatThrownBy(() -> commands.confirm(owner, request, new Confirmation(version - 1)))
                .isInstanceOf(ApiException.class);
        var architecture = commands.confirm(owner, request, new Confirmation(version));
        assertThat(commands.confirm(owner, request, new Confirmation(version)).jobId()).isEqualTo(architecture.jobId());
        var confirmed = queries.status(owner, request).confirmedBrief();
        assertThat(confirmed.has("CurrentLevel")).isFalse();
        assertThat(confirmed.path("currentLevel").asString()).isEqualTo("beginner");
        assertThat(confirmed.path("version").asInt()).isEqualTo(2);
        assertThat(confirmed.path("confirmedAt").asString()).isNotBlank();
        assertThat(confirmed.path("resolution").path("confirmedByUser").asBoolean()).isTrue();
        var evidence = confirmed.path("resolution").path("evidence");
        assertThat(evidence.size()).isEqualTo(1);
        assertThat(evidence.get(0).path("fieldPath").asString()).isEqualTo("currentLevel");
        assertThat(evidence.get(0).path("confirmed").asBoolean()).isTrue();
        var architectureCommand = reserve(architecture.jobId());
        var sentBrief = architectureCommand.command().input().path("Brief");
        assertThat(sentBrief.path("resolution").path("confirmedByUser").asBoolean()).isTrue();
        assertThat(sentBrief.path("targetLevel").asString()).isEqualTo("intermediate");
        execution.apply(successful(architectureCommand, """
                {"Course":{"Language":"fr","Title":"Linux","Synopsis":"Les bases","CurrentLevel":"beginner",
                   "TargetLevel":"intermediate","Modules":[{"Order":1,"Title":"Terminal","Description":"Commandes"}]},"Raw":{}}
                """));
        var plan = dispatch.pending().stream().filter(c -> c.request().equals(request)).findFirst().orElseThrow();
        execution.apply(successful(reserve(plan.job()), """
                {"Lessons":[{"Order":1,"Title":"ls","Type":"theory","EstimatedDurationMinutes":10,
                   "LearningGoal":"Lister les fichiers","RequiresDiagram":false}],"Raw":{}}
                """));
        var lesson = dispatch.pending().stream().filter(c -> c.request().equals(request)).findFirst().orElseThrow();
        execution.apply(successful(reserve(lesson.job()), """
                {"ContentMarkdown":"# Lister les fichiers","Raw":{},"Exercises":[],"Quizzes":[]}
                """));

        assertThat(queries.status(owner, request).pipelineStatus()).isEqualTo("completed");
        assertThat(queries.result(owner, request).course()).isNotNull();
        assertThat(tracking.snapshot(owner, request).path("contentComplete").asBoolean()).isTrue();
        assertThat(tracking.events(owner, request, 0, 10).items()).isNotEmpty();
        assertThat(jdbc.sql("""
                select count(*) from generation_result_inbox i join generation_jobs j on j.id = i.job_id
                where j.request_id = :request
                """).param("request", request).query(Long.class).single()).isEqualTo(5L);
    }

    @Test
    void aLateResultCannotOverwriteANewerDispatch() {
        String owner = "generation-retry-" + UUID.randomUUID();
        var started = commands.start(owner, new Start("Apprendre Java"), "");
        var attempt = reserve(started.jobId());
        execution.apply(new WorkerResult(2, started.jobId(), started.requestId(), Kind.analysis,
                attempt.command().dispatchSeq(), "failed", null, "provider_unavailable", true));
        execution.apply(successful(attempt, """
                {"Decision":"out_of_scope","PromptVersion":"test","Update":{},"Raw":{}}
                """));
        var job = queries.job(owner, started.jobId());
        assertThat(job.status()).isEqualTo("retry_scheduled");
        assertThat(job.attemptCount()).isEqualTo(1);
    }

    @Test
    void aFailureWithoutRetryableIsTerminal() {
        String owner = "generation-failure-" + UUID.randomUUID();
        var started = commands.start(owner, new Start("Apprendre Java"), "");
        var attempt = reserve(started.jobId());
        execution.apply(new WorkerResult(2, started.jobId(), started.requestId(), Kind.analysis,
                attempt.command().dispatchSeq(), "failed", null, "provider_unavailable", null));
        var job = queries.job(owner, started.jobId());
        assertThat(job.status()).isEqualTo("failed");
        assertThat(job.attemptCount()).isEqualTo(1);
    }

    private GenerationExecution.Reservation reserve(UUID jobId) {
        var candidate = dispatch.pending().stream().filter(c -> c.job().equals(jobId)).findFirst().orElseThrow();
        var reservation = execution.reserve(candidate);
        assertThat(reservation).isNotNull();
        dispatch.markPublished(candidate, reservation.token());
        return reservation;
    }

    private WorkerResult successful(GenerationExecution.Reservation reservation, String output) {
        var command = reservation.command();
        JsonNode payload = json.readTree(output);
        return new WorkerResult(2, command.jobId(), command.requestId(), command.kind(), command.dispatchSeq(),
                "success", payload, null, false);
    }
}
