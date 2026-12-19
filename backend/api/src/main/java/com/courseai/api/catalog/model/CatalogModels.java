package com.courseai.api.catalog.model;

import java.time.Instant;
import java.util.List;
import java.util.Locale;
import java.util.Set;
import java.util.UUID;

import com.courseai.api.common.http.ApiException;
import com.courseai.api.common.http.PageResponse.Pagination;
import tools.jackson.databind.JsonNode;

public final class CatalogModels {

    private CatalogModels() {}

    public record CourseFilter(String search, String language, String status, String sortColumn,
                        String direction, Pagination pagination) {

        private static final Set<String> STATUSES = Set.of("analysis_pending", "analysis_completed",
                "architecture_generating", "structure_generated", "lessons_generating", "lessons_generated",
                "content_generating", "completed", "failed", "partial");

        public static CourseFilter parse(String search, String language, String status, String orderBy,
                                  String direction, Pagination page) {
            var lang = language.strip().toLowerCase(Locale.ROOT);
            var state = status.strip().toLowerCase(Locale.ROOT);
            if ((!lang.isEmpty() && !Set.of("fr", "en").contains(lang))
                    || (!state.isEmpty() && !STATUSES.contains(state))) {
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

    public record Summary(UUID id, UUID requestId, String language, String status, String title, String synopsis,
                   String currentLevel, String targetLevel, Instant createdAt, Instant updatedAt) {}

    public record Course(Summary summary, String initialUserPrompt, String targetAudience, JsonNode prerequisites,
                  JsonNode goals, JsonNode acquiredSkills, String finalProjectTitle, String finalProjectDescription,
                  JsonNode finalProjectConstraints) {}

    public record CourseDetail(UUID id, UUID requestId, String language, String status, String title, String synopsis,
                        String currentLevel, String targetLevel, Instant createdAt, Instant updatedAt,
                        String initialUserPrompt, String targetAudience, JsonNode prerequisites, JsonNode goals,
                        JsonNode acquiredSkills, String finalProjectTitle, String finalProjectDescription,
                        JsonNode finalProjectConstraints, int totalDurationMinutes, int progressPercent,
                        List<ModuleDetail> modules, boolean completed) {}

    public record Module(UUID id, UUID courseId, int order, String title, String description, JsonNode keyLearningPoints,
                  Instant createdAt, Instant updatedAt) {}

    public record ModuleDetail(UUID id, UUID courseId, int order, String title, String description,
                        JsonNode keyLearningPoints, Instant createdAt, Instant updatedAt, int totalDurationMinutes,
                        List<LessonDetail> lessons, boolean completed) {}

    public record Lesson(UUID id, UUID moduleId, int order, String title, String type, int estimatedDurationMinutes,
                  String learningGoal, boolean requiresDiagram, JsonNode technicalKeywords, String contentMarkdown,
                  Instant completedAt, Instant createdAt, Instant updatedAt) {}

    public record LessonDetail(UUID id, UUID moduleId, int order, String title, String type, int estimatedDurationMinutes,
                        String learningGoal, boolean requiresDiagram, JsonNode technicalKeywords,
                        String contentMarkdown, List<Exercise> exercises, List<Quiz> quizzes, boolean hasContent,
                        boolean hasStructuredActivities, boolean completed, Instant completedAt,
                        Instant createdAt, Instant updatedAt) {}

    public record Exercise(UUID id, UUID lessonId, String type, String difficulty, String title, String objective,
                    String instructionsMarkdown, String contentMarkdown, JsonNode payload,
                    Instant createdAt, Instant updatedAt) {}

    public record Quiz(UUID id, UUID lessonId, String type, String difficulty, String title, String objective,
                List<Question> questions, Instant createdAt, Instant updatedAt) {}

    public record Question(int order, String type, String question, List<Option> options) {}
    public record Option(int order, String text) {}
    public record ExerciseSolution(UUID exerciseId, String correctionMarkdown) {}
    public record QuestionSolution(int order, Answer answer, String correction) {}
    public record Answer(String answer, JsonNode answers) {}
    public record QuizSolution(UUID quizId, List<QuestionSolution> questions) {}
    public record Solutions(UUID lessonId, List<ExerciseSolution> exercises, List<QuizSolution> quizzes) {}
}
