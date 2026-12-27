package com.courseai.api.catalog;

import com.courseai.api.catalog.repository.MdxCatalogRepository;
import com.courseai.api.catalog.service.CatalogService;
import com.courseai.api.common.http.ApiException;
import com.courseai.api.common.http.PageResponse.Pagination;
import com.courseai.api.generation.model.GenerationModels.RequirementsStatus;
import com.courseai.api.generation.repository.RetentionRepository;
import com.courseai.api.generation.service.GenerationQueryService;
import com.courseai.api.quiz.model.QuizModels.Answer;
import com.courseai.api.quiz.model.QuizModels.AttemptResult;
import com.courseai.api.quiz.model.QuizModels.Submission;
import com.courseai.api.quiz.service.QuizService;

import java.nio.file.Files;
import java.nio.file.Path;
import java.time.Duration;
import java.util.List;
import java.util.UUID;

import io.micrometer.core.instrument.MeterRegistry;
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
import tools.jackson.databind.json.JsonMapper;

import static com.courseai.api.catalog.model.CatalogModels.CourseFilter;
import static com.courseai.api.catalog.model.CatalogModels.CourseStatus;
import static org.assertj.core.api.Assertions.*;
import static org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.jwt;
import static org.springframework.security.test.web.servlet.setup.SecurityMockMvcConfigurers.springSecurity;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.header;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

@SpringBootTest
@ActiveProfiles("test")
class CatalogQueryTests {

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

    @Autowired private CatalogService catalog;
    @Autowired private GenerationQueryService generations;
    @Autowired private RetentionRepository retention;
    @Autowired private QuizService quizzes;
    @Autowired private MdxCatalogRepository catalogs;
    @Autowired private JsonMapper json;
    @Autowired private WebApplicationContext web;
    @Autowired private JdbcClient jdbc;
    @Autowired private MeterRegistry meters;

    private record Seed(UUID request, UUID course, List<UUID> modules, List<UUID> lessons) {}

    /** Two modules with two and one lessons. The last lesson has no content yet and no quiz exists. */
    private Seed seed(String owner, String title) {
        var request = UUID.randomUUID();
        var course = UUID.randomUUID();
        var modules = List.of(UUID.randomUUID(), UUID.randomUUID());
        var lessons = List.of(UUID.randomUUID(), UUID.randomUUID(), UUID.randomUUID());
        jdbc.sql("""
                insert into generation_requests(id, owner_id, initial_user_prompt, pipeline_status, current_step, updated_at)
                values (:id, :owner, 'prompt', 'running', 'lesson_content', current_timestamp)
                """).param("id", request).param("owner", owner).update();
        jdbc.sql("""
                insert into courses(id, request_id, owner_id, language, status, initial_user_prompt, title, synopsis,
                    current_level, target_level, mdx_catalog_version)
                values (:id, :request, :owner, 'fr', 'content_generating', 'prompt', :title, 'Synopsis',
                    'beginner', 'intermediate', 1)
                """).param("id", course).param("request", request).param("owner", owner).param("title", title).update();
        for (int i = 0; i < modules.size(); i++) {
            jdbc.sql("""
                    insert into modules(id, course_id, module_order, title, description)
                    values (:id, :course, :order, :title, 'Description')
                    """).param("id", modules.get(i)).param("course", course).param("order", i + 1)
                    .param("title", "Module " + (i + 1)).update();
        }
        int[][] placement = {{0, 1}, {0, 2}, {1, 1}};
        for (int i = 0; i < lessons.size(); i++) {
            jdbc.sql("""
                    insert into lessons(id, module_id, lesson_order, title, estimated_minutes, learning_goal,
                        content_mdx, key_takeaways, mdx_components_version)
                    values (:id, :module, :order, :title, 10, 'Goal', :content, '["A retenir"]', 1)
                    """).param("id", lessons.get(i)).param("module", modules.get(placement[i][0]))
                    .param("order", placement[i][1]).param("title", "Lesson " + i)
                    .param("content", i == 2 ? null : "# Lesson " + i).update();
        }
        return new Seed(request, course, modules, lessons);
    }

    /** One question whose right option is "a". */
    private UUID quiz(Seed seed, String scope, UUID target) {
        var id = UUID.randomUUID();
        jdbc.sql("""
                insert into quizzes(id, course_id, scope, module_id, lesson_id, title, objective, questions)
                values (:id, :course, cast(:scope as quiz_scope), :module, :lesson, 'Quiz', 'Objective', cast(:questions as jsonb))
                """).param("id", id).param("course", seed.course()).param("scope", scope)
                .param("module", scope.equals("module") ? target : null).param("lesson", scope.equals("lesson") ? target : null)
                .param("questions", """
                        [{"order":1,"type":"single_choice","question":"Q?","options":[{"id":"a","text":"A"},{"id":"b","text":"B"}],
                          "answer":["a"],"explanation":"Because","sourceLessonId":"%s"}]
                        """.formatted(seed.lessons().getFirst())).update();
        return id;
    }

    private AttemptResult answer(String owner, UUID quiz, String option) {
        return quizzes.attempt(owner, quiz, new Submission(List.of(new Answer(1, List.of(option)))));
    }

    @Test
    void courseDetailGroupsLessonsInReadingOrder() {
        String owner = "catalog-" + UUID.randomUUID();
        var seed = seed(owner, "Linux");

        var course = catalog.course(owner, seed.course());

        assertThat(course.modules()).extracting(module -> module.title()).containsExactly("Module 1", "Module 2");
        var first = course.modules().getFirst();
        assertThat(first.lessons()).extracting(lesson -> lesson.order()).containsExactly(1, 2);
        assertThat(first.estimatedMinutes()).isEqualTo(20);
        assertThat(course.estimatedMinutes()).isEqualTo(30);
        assertThat(first.lessons().getFirst().componentsVersion()).isEqualTo(1);
        assertThat(first.lessons().getFirst().keyTakeaways().get(0).asString()).isEqualTo("A retenir");
        assertThat(course.modules().get(1).lessons().getFirst().content()).isNull();
        assertThat(course.quiz()).isNull();
        assertThat(course.progressPercent()).isZero();
        assertThat(catalog.module(owner, seed.modules().getFirst()).lessons()).hasSize(2);
        assertThat(catalog.modules(owner, seed.course())).hasSize(2);
        assertThat(catalog.lessons(owner, seed.modules().getFirst())).hasSize(2);
    }

    @Test
    void passedQuizzesUnlockTheModuleThenTheFinalQuiz() {
        String owner = "catalog-progress-" + UUID.randomUUID();
        var seed = seed(owner, "Git");
        var lessonQuizzes = seed.lessons().stream().map(lesson -> quiz(seed, "lesson", lesson)).toList();
        var moduleQuizzes = seed.modules().stream().map(module -> quiz(seed, "module", module)).toList();
        var finalQuiz = quiz(seed, "course", null);

        assertThat(catalog.course(owner, seed.course()).modules().getFirst().quiz().unlocked()).isFalse();
        assertThatThrownBy(() -> quizzes.quiz(owner, moduleQuizzes.getFirst()))
                .isInstanceOf(ApiException.class).hasMessageContaining("must be passed first");
        assertThatThrownBy(() -> answer(owner, finalQuiz, "a")).isInstanceOf(ApiException.class);

        assertThat(answer(owner, lessonQuizzes.getFirst(), "b").passed()).isFalse();
        assertThat(catalog.lesson(owner, seed.lessons().getFirst()).completed()).isFalse();
        assertThat(answer(owner, lessonQuizzes.getFirst(), "a").passed()).isTrue();
        // A later failure does not take the validation back.
        assertThat(answer(owner, lessonQuizzes.getFirst(), "b").passed()).isFalse();
        assertThat(catalog.lesson(owner, seed.lessons().getFirst()).completed()).isTrue();
        assertThat(catalog.course(owner, seed.course()).progressPercent()).isEqualTo(16);
        assertThat(catalog.list(owner, filter("", "")).items()).singleElement()
                .satisfies(summary -> assertThat(summary.progressPercent()).isEqualTo(16));

        answer(owner, lessonQuizzes.get(1), "a");
        var module = catalog.module(owner, seed.modules().getFirst());
        assertThat(module.quiz().unlocked()).isTrue();
        assertThat(module.completed()).isFalse();
        var failed = answer(owner, moduleQuizzes.getFirst(), "b");
        assertThat(failed.questions().getFirst().lessonToReview().title()).isEqualTo("Lesson 0");
        answer(owner, moduleQuizzes.getFirst(), "a");
        assertThat(catalog.course(owner, seed.course()).quiz().unlocked()).isFalse();

        answer(owner, lessonQuizzes.get(2), "a");
        answer(owner, moduleQuizzes.get(1), "a");
        assertThat(catalog.course(owner, seed.course()).quiz().unlocked()).isTrue();
        assertThat(catalog.course(owner, seed.course()).completed()).isFalse();
        answer(owner, finalQuiz, "a");
        var finished = catalog.course(owner, seed.course());
        assertThat(finished.completed()).isTrue();
        assertThat(finished.progressPercent()).isEqualTo(100);
    }

    @Test
    void aQuizHidesItsAnswersAndStaysWithItsOwner() throws Exception {
        String owner = "catalog-owner-" + UUID.randomUUID();
        var seed = seed(owner, "Docker");
        var quiz = quiz(seed, "lesson", seed.lessons().getFirst());
        var mvc = MockMvcBuilders.webAppContextSetup(web).apply(springSecurity()).build();
        var user = jwt().jwt(token -> token.subject(owner));
        var stranger = jwt().jwt(token -> token.subject("someone-else"));

        mvc.perform(get("/api/quizzes/{id}", quiz).with(user)).andExpect(status().isOk())
                .andExpect(jsonPath("$.passingScorePercent").value(80))
                .andExpect(jsonPath("$.questions[0].options.length()").value(2))
                .andExpect(jsonPath("$..answer").isEmpty()).andExpect(jsonPath("$..explanation").isEmpty());
        mvc.perform(get("/api/quizzes/{id}", quiz).with(stranger)).andExpect(status().isNotFound());
        String body = "{\"answers\":[{\"questionOrder\":1,\"selectedOptionIds\":[\"a\"]}]}";
        mvc.perform(post("/api/quizzes/{id}/attempts", quiz).with(stranger).contentType(MediaType.APPLICATION_JSON)
                .content(body)).andExpect(status().isNotFound());
        mvc.perform(post("/api/quizzes/{id}/attempts", quiz).with(user).contentType(MediaType.APPLICATION_JSON)
                        .content(body)).andExpect(status().isOk()).andExpect(jsonPath("$.scorePercent").value(100))
                .andExpect(jsonPath("$.questions[0].correctOptionIds[0]").value("a"))
                .andExpect(jsonPath("$.questions[0].explanation").value("Because"));
        assertThatThrownBy(() -> catalog.lesson("someone-else", seed.lessons().getFirst())).isInstanceOf(ApiException.class);
        assertThatThrownBy(() -> catalog.course("someone-else", seed.course())).isInstanceOf(ApiException.class);
    }

    @Test
    void theFirstMdxCatalogIsTheOneTheWorkerTests() throws Exception {
        var expected = json.readTree(Files.readString(
                Path.of("..", "workers", "internal", "domain", "course", "testdata", "mdx", "catalog.v1.json")));
        assertThat(catalogs.published(1)).contains(expected);
        var mvc = MockMvcBuilders.webAppContextSetup(web).apply(springSecurity()).build();
        var user = jwt().jwt(token -> token.subject("catalog-reader"));
        mvc.perform(get("/api/mdx-catalog/1").with(user)).andExpect(status().isOk())
                .andExpect(jsonPath("$.version").value(1))
                .andExpect(header().string("Cache-Control", "max-age=31536000, private, immutable"));
        mvc.perform(get("/api/mdx-catalog/99").with(user)).andExpect(status().isNotFound());
        assertThatThrownBy(() -> jdbc.sql("update mdx_catalog_versions set catalog = jsonb_set(catalog, '{maxDepth}', '9')")
                .update()).hasMessageContaining("immutable");
    }

    @Test
    void countsTheLessonsShownAsPlainMarkdown() throws Exception {
        String owner = "catalog-fallback-" + UUID.randomUUID();
        var lesson = seed(owner, "MDX").lessons().getFirst();
        var mvc = MockMvcBuilders.webAppContextSetup(web).apply(springSecurity()).build();
        var counter = meters.counter("courseai.lesson_mdx.fallbacks", "components_version", "1");
        double before = counter.count();

        mvc.perform(post("/api/lessons/{id}/markdown-fallbacks", lesson).with(jwt().jwt(token -> token.subject("someone-else"))))
                .andExpect(status().isNotFound());
        mvc.perform(post("/api/lessons/{id}/markdown-fallbacks", lesson).with(jwt().jwt(token -> token.subject(owner))))
                .andExpect(status().isNoContent());

        assertThat(counter.count() - before).isEqualTo(1);
    }

    @Test
    void searchTreatsWildcardsLiterallyAndFiltersByStatus() {
        String owner = "catalog-search-" + UUID.randomUUID();
        seed(owner, "100% Linux");
        seed(owner, "Linux 100 commandes");

        assertThat(catalog.list(owner, filter("100%", "")).items()).extracting(summary -> summary.title())
                .containsExactly("100% Linux");
        assertThat(catalog.list(owner, filter("_", "")).totalItems()).isZero();
        assertThat(catalog.list(owner, filter("linux", "")).totalItems()).isEqualTo(2);
        assertThat(catalog.list(owner, filter("", "content_generating")).totalItems()).isEqualTo(2);
        assertThat(catalog.list(owner, filter("", "completed")).totalItems()).isZero();
    }

    @Test
    void generationListReadsCourseSessionAndContentStateInOneQuery() {
        String owner = "generation-list-" + UUID.randomUUID();
        var seed = seed(owner, "Kubernetes");

        var page = generations.list(owner, "running", new Pagination(1, 20));

        assertThat(page.items()).singleElement().satisfies(summary -> {
            assertThat(summary.requestId()).isEqualTo(seed.request());
            assertThat(summary.courseId()).isEqualTo(seed.course());
            assertThat(summary.courseStatus()).isEqualTo(CourseStatus.content_generating);
            assertThat(summary.contentComplete()).isFalse();
            assertThat(summary.requirementsStatus()).isEqualTo(RequirementsStatus.analyzing);
        });
        assertThat(generations.status(owner, seed.request()).initialUserPrompt()).isEqualTo("prompt");
        assertThat(generations.list(owner, "completed", new Pagination(1, 20)).totalItems()).isZero();
        assertThatThrownBy(() -> generations.list(owner, "unknown", new Pagination(1, 20)))
                .isInstanceOf(ApiException.class);
    }

    @Test
    void retentionRemovesOldEventsAndMarksTheHistoryIncomplete() {
        String owner = "retention-" + UUID.randomUUID();
        var seed = seed(owner, "Retention");
        jdbc.sql("update generation_events set occurred_at = current_timestamp - interval '100 days' where request_id = :id")
                .param("id", seed.request()).update();

        int deleted = retention.purgeEvents(Duration.ofDays(90), 1000);

        assertThat(deleted).isPositive();
        assertThat(jdbc.sql("select count(*) from generation_events where request_id = :id")
                .param("id", seed.request()).query(Long.class).single()).isZero();
        assertThat(jdbc.sql("select history_complete from generation_requests where id = :id")
                .param("id", seed.request()).query(Boolean.class).single()).isFalse();
        assertThat(retention.purgePublishedOutbox(Duration.ofDays(7), 1000)).isNotNegative();
        assertThat(retention.purgeResultInbox(Duration.ofDays(30), 1000)).isNotNegative();
        assertThat(retention.purgeRetryCommands(Duration.ofDays(7), 1000)).isNotNegative();
        assertThat(retention.purgeRateLimitBudgets(Duration.ofDays(1), 1000)).isNotNegative();
    }

    @Test
    void aCourseCannotBelongToAnotherOwnerThanItsRequest() {
        String owner = "owner-consistency-" + UUID.randomUUID();
        var seed = seed(owner, "Owner");
        assertThatThrownBy(() -> jdbc.sql("update courses set owner_id = 'intruder' where id = :id")
                .param("id", seed.course()).update()).hasMessageContaining("courses_request_owner_fkey");
    }

    @Test
    void onlyTheCourseStatusesTheApiWritesExist() {
        assertThat(jdbc.sql("select enum_range(null::course_generation_status)::text").query(String.class).single())
                .isEqualTo("{lessons_generating,content_generating,completed,failed,partial}");
        assertThat(jdbc.sql("select column_default from information_schema.columns "
                + "where table_name = 'courses' and column_name = 'status'").query(String.class).single())
                .startsWith("'lessons_generating'");
        assertThatThrownBy(() -> filter("", "analysis_completed")).isInstanceOf(ApiException.class);
    }

    private static CourseFilter filter(String search, String status) {
        return CourseFilter.parse(search, "", status, "", "", new Pagination(1, 20));
    }

}
