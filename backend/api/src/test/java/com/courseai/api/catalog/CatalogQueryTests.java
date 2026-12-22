package com.courseai.api.catalog;

import com.courseai.api.catalog.service.CatalogService;
import com.courseai.api.common.http.ApiException;
import com.courseai.api.common.http.PageResponse.Pagination;
import com.courseai.api.generation.model.GenerationModels.RequirementsStatus;
import com.courseai.api.generation.repository.RetentionRepository;
import com.courseai.api.generation.service.GenerationQueryService;

import java.time.Duration;
import java.util.UUID;

import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.context.DynamicPropertyRegistry;
import org.springframework.test.context.DynamicPropertySource;
import org.testcontainers.postgresql.PostgreSQLContainer;
import org.testcontainers.utility.DockerImageName;

import static com.courseai.api.catalog.model.CatalogModels.CourseFilter;
import static com.courseai.api.catalog.model.CatalogModels.CourseStatus;
import static org.assertj.core.api.Assertions.*;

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
    @Autowired private JdbcClient jdbc;

    private record Seed(UUID request, UUID course, UUID firstModule, UUID firstLesson, UUID emptyLesson) {}

    /** Two modules; the first lesson has an exercise and a quiz, the last lesson has no content yet. */
    private Seed seed(String owner, String title) {
        var request = UUID.randomUUID();
        var course = UUID.randomUUID();
        var modules = new UUID[] {UUID.randomUUID(), UUID.randomUUID()};
        var lessons = new UUID[] {UUID.randomUUID(), UUID.randomUUID(), UUID.randomUUID()};
        jdbc.sql("""
                insert into generation_requests(id, owner_id, initial_user_prompt, pipeline_status, current_step, updated_at)
                values (:id, :owner, 'prompt', 'running', 'lesson_content', current_timestamp)
                """).param("id", request).param("owner", owner).update();
        jdbc.sql("""
                insert into courses(id, request_id, owner_id, language, status, initial_user_prompt, title, synopsis,
                    current_level, target_level)
                values (:id, :request, :owner, 'fr', 'content_generating', 'prompt', :title, 'Synopsis',
                    'beginner', 'intermediate')
                """).param("id", course).param("request", request).param("owner", owner).param("title", title).update();
        for (int i = 0; i < modules.length; i++) {
            jdbc.sql("""
                    insert into modules(id, course_id, module_order, title, description)
                    values (:id, :course, :order, :title, 'Description')
                    """).param("id", modules[i]).param("course", course).param("order", i + 1)
                    .param("title", "Module " + (i + 1)).update();
        }
        int[][] placement = {{0, 1}, {0, 2}, {1, 1}};
        for (int i = 0; i < lessons.length; i++) {
            jdbc.sql("""
                    insert into lessons(id, module_id, lesson_order, title, type, estimated_duration_minutes,
                        learning_goal, content_markdown)
                    values (:id, :module, :order, :title, 'theory', 10, 'Goal', :content)
                    """).param("id", lessons[i]).param("module", modules[placement[i][0]])
                    .param("order", placement[i][1]).param("title", "Lesson " + i)
                    .param("content", i == 2 ? null : "# Lesson " + i).update();
        }
        jdbc.sql("""
                insert into lesson_exercises(lesson_id, type, difficulty, title, objective, instructions_markdown,
                    content_markdown, correction_markdown, payload)
                values (:lesson, 'coding', 'beginner', 'Exercise', 'Objective', 'Do it', '', 'Solution', '{"hints":["h"]}')
                """).param("lesson", lessons[0]).update();
        jdbc.sql("""
                insert into lesson_quizzes(lesson_id, type, difficulty, title, objective, questions)
                values (:lesson, 'single_choice', 'beginner', 'Quiz', 'Objective',
                    '[{"order":1,"type":"single_choice","question":"Q?","options":[{"order":1,"text":"A"}],
                      "answer":{"answer":"A"},"correction":"Because"}]')
                """).param("lesson", lessons[0]).update();
        return new Seed(request, course, modules[0], lessons[0], lessons[2]);
    }

    @Test
    void courseDetailGroupsLessonsAndActivitiesInReadingOrder() {
        String owner = "catalog-" + UUID.randomUUID();
        var seed = seed(owner, "Linux");

        var course = catalog.course(owner, seed.course());

        assertThat(course.modules()).extracting(module -> module.title()).containsExactly("Module 1", "Module 2");
        var first = course.modules().getFirst();
        assertThat(first.lessons()).extracting(lesson -> lesson.order()).containsExactly(1, 2);
        assertThat(first.totalDurationMinutes()).isEqualTo(20);
        var lesson = first.lessons().getFirst();
        assertThat(lesson.exercises()).singleElement().satisfies(exercise ->
                assertThat(exercise.payload().path("hints").get(0).asString()).isEqualTo("h"));
        assertThat(lesson.quizzes()).singleElement().satisfies(quiz ->
                assertThat(quiz.questions()).singleElement().satisfies(q -> assertThat(q.question()).isEqualTo("Q?")));
        assertThat(course.modules().get(1).lessons().getFirst().hasContent()).isFalse();
        assertThat(course.totalDurationMinutes()).isEqualTo(30);
        assertThat(catalog.module(owner, seed.firstModule()).lessons()).hasSize(2);
        assertThat(catalog.modules(owner, seed.course())).hasSize(2);
        assertThat(catalog.lessons(owner, seed.firstModule())).hasSize(2);
    }

    @Test
    void activitiesAndSolutionsStayWithTheirOwner() {
        String owner = "catalog-owner-" + UUID.randomUUID();
        var seed = seed(owner, "Docker");

        assertThatThrownBy(() -> catalog.lesson("someone-else", seed.firstLesson())).isInstanceOf(ApiException.class);
        assertThatThrownBy(() -> catalog.solutions("someone-else", seed.firstLesson())).isInstanceOf(ApiException.class);
        assertThatThrownBy(() -> catalog.course("someone-else", seed.course())).isInstanceOf(ApiException.class);
        var solutions = catalog.solutions(owner, seed.firstLesson());
        assertThat(solutions.exercises()).singleElement()
                .satisfies(exercise -> assertThat(exercise.correctionMarkdown()).isEqualTo("Solution"));
        assertThat(solutions.quizzes().getFirst().questions().getFirst().correction()).isEqualTo("Because");
    }

    @Test
    void completionIsStoredOnceAndRequiresContent() {
        String owner = "catalog-complete-" + UUID.randomUUID();
        var seed = seed(owner, "Git");
        long revision = revision(seed.request());

        var completed = catalog.complete(owner, seed.firstLesson());
        var again = catalog.complete(owner, seed.firstLesson());

        assertThat(completed.completed()).isTrue();
        assertThat(completed.completedAt()).isNotNull().isEqualTo(again.completedAt());
        assertThat(catalog.lesson(owner, seed.firstLesson()).completedAt()).isEqualTo(completed.completedAt());
        assertThat(revision(seed.request())).isGreaterThan(revision);
        assertThatThrownBy(() -> catalog.complete(owner, seed.emptyLesson()))
                .isInstanceOf(ApiException.class).hasMessageContaining("lesson content must be generated");
        assertThatThrownBy(() -> catalog.complete("someone-else", seed.firstLesson())).isInstanceOf(ApiException.class);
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
            assertThat(summary.requirementsStatus()).isEqualTo(RequirementsStatus.collecting);
        });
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

    private long revision(UUID request) {
        return jdbc.sql("select tracking_revision from generation_requests where id = :id").param("id", request)
                .query(Long.class).single();
    }
}
