package com.courseai.api.catalog.model;

import java.time.Instant;
import java.util.Arrays;
import java.util.List;
import java.util.Locale;
import java.util.Set;
import java.util.UUID;

import com.courseai.api.common.http.ApiException;
import com.courseai.api.common.http.PageResponse.Pagination;
import tools.jackson.databind.JsonNode;

public final class CatalogModels {

    private CatalogModels() {}

    /** Constant names are the wire and database values. */
    public enum CourseStatus {
        lessons_generating, content_generating, completed, failed, partial
    }

    public record CourseFilter(String search, String language, String status, String sortColumn,
                        String direction, Pagination pagination) {

        public static CourseFilter parse(String search, String language, String status, String orderBy,
                                  String direction, Pagination page) {
            var lang = language.strip().toLowerCase(Locale.ROOT);
            var state = status.strip().toLowerCase(Locale.ROOT);
            if ((!lang.isEmpty() && !Set.of("fr", "en").contains(lang))
                    || (!state.isEmpty() && Arrays.stream(CourseStatus.values()).noneMatch(s -> s.name().equals(state)))) {
                throw ApiException.badRequest("invalid course status or language");
            }
            String column = switch (orderBy.strip().toLowerCase(Locale.ROOT)) {
                case "createdat", "created_at" -> "created_at";
                case "", "updatedat", "updated_at" -> "updated_at";
                case "title" -> "title";
                case "status" -> "status";
                default -> throw ApiException.badRequest("invalid orderBy query parameter");
            };
            var sort = direction.strip().toLowerCase(Locale.ROOT);
            if (!Set.of("", "asc", "desc").contains(sort)) {
                throw ApiException.badRequest("invalid orderDirection query parameter");
            }
            return new CourseFilter(search.strip(), lang, state, column, sort.isEmpty() ? "desc" : sort, page);
        }
    }

    public record Summary(UUID id, UUID requestId, String language, CourseStatus status, String title, String synopsis,
                   String currentLevel, String targetLevel, int progressPercent, Instant createdAt,
                   Instant updatedAt) {}

    public record Course(Summary summary, String initialUserPrompt, String targetAudience, JsonNode prerequisites,
                  JsonNode goals, JsonNode acquiredSkills) {}

    /** The course is completed once the final quiz is passed. */
    public record CourseDetail(UUID id, UUID requestId, String language, CourseStatus status, String title, String synopsis,
                        String currentLevel, String targetLevel, Instant createdAt, Instant updatedAt,
                        String initialUserPrompt, String targetAudience, JsonNode prerequisites, JsonNode goals,
                        JsonNode acquiredSkills, int estimatedMinutes, int progressPercent,
                        List<ModuleDetail> modules, QuizState quiz, boolean completed) {}

    public record Module(UUID id, UUID courseId, int order, String title, String description, JsonNode keyLearningPoints,
                  Instant createdAt, Instant updatedAt) {}

    /** The module is completed once its quiz is passed. */
    public record ModuleDetail(UUID id, UUID courseId, int order, String title, String description,
                        JsonNode keyLearningPoints, Instant createdAt, Instant updatedAt, int estimatedMinutes,
                        List<LessonDetail> lessons, QuizState quiz, boolean completed) {}

    /** The content is restricted MDX, to render with the component catalog of that version. */
    public record LessonDetail(UUID id, UUID moduleId, int order, String title, String learningGoal, int estimatedMinutes,
                        JsonNode technicalKeywords, String content, int componentsVersion, JsonNode keyTakeaways,
                        UUID quizId, boolean completed, Instant createdAt, Instant updatedAt) {}

    /** Quiz of a module or final quiz, without its questions. */
    public record QuizState(UUID id, boolean unlocked, boolean passed) {}
}
