package com.courseai.api.catalog.service;

import com.courseai.api.catalog.repository.CatalogRepository;

import java.util.List;
import java.util.UUID;
import java.util.stream.StreamSupport;

import com.courseai.api.common.http.ApiException;
import com.courseai.api.common.http.PageResponse;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.node.JsonNodeFactory;

import com.courseai.api.catalog.model.CatalogModels.Module;

import static com.courseai.api.catalog.model.CatalogModels.*;

@Service
@Transactional(readOnly = true)
public class CatalogService {

    private final CatalogRepository repository;

    CatalogService(CatalogRepository repository) {
        this.repository = repository;
    }

    public PageResponse<Summary> list(String owner, CourseFilter filter) {
        return filter.pagination().result(repository.summaries(owner, filter), repository.count(owner, filter));
    }

    public CourseDetail course(String owner, UUID id) {
        var course = requireCourse(owner, id);
        var summary = course.summary();
        var modules = repository.modules(owner, id).stream().map(module -> moduleDetail(owner, module)).toList();
        var lessons = modules.stream().flatMap(module -> module.lessons().stream()).toList();
        long completed = lessons.stream().filter(LessonDetail::completed).count();
        int progress = lessons.isEmpty() ? 0 : (int) (completed * 100 / lessons.size());
        return new CourseDetail(summary.id(), summary.requestId(), summary.language(), summary.status(),
                summary.title(), summary.synopsis(), summary.currentLevel(), summary.targetLevel(),
                summary.createdAt(), summary.updatedAt(), course.initialUserPrompt(), course.targetAudience(),
                course.prerequisites(), course.goals(), course.acquiredSkills(), course.finalProjectTitle(),
                course.finalProjectDescription(), course.finalProjectConstraints(),
                modules.stream().mapToInt(ModuleDetail::totalDurationMinutes).sum(), progress, modules,
                !modules.isEmpty() && modules.stream().allMatch(ModuleDetail::completed));
    }

    @Transactional
    public void delete(String owner, UUID id) {
        if (!repository.deleteCourse(owner, id)) {
            throw ApiException.notFound("course");
        }
    }

    public List<ModuleDetail> modules(String owner, UUID course) {
        requireCourse(owner, course);
        return repository.modules(owner, course).stream().map(module -> moduleDetail(owner, module)).toList();
    }

    public ModuleDetail module(String owner, UUID id) {
        return moduleDetail(owner, requireModule(owner, id));
    }

    public List<LessonDetail> lessons(String owner, UUID module) {
        requireModule(owner, module);
        return repository.lessons(owner, module).stream().map(this::lessonDetail).toList();
    }

    public LessonDetail lesson(String owner, UUID id) {
        return lessonDetail(requireLesson(owner, id));
    }

    @Transactional
    public LessonDetail complete(String owner, UUID id) {
        if (!repository.lockLessonRequest(owner, id)) {
            throw ApiException.notFound("lesson");
        }
        var lesson = lesson(owner, id);
        if (!lesson.hasContent()) {
            throw ApiException.conflict("lesson_completion_not_ready", "lesson content must be generated before completion");
        }
        repository.markComplete(owner, id);
        return lesson(owner, id);
    }

    public Solutions solutions(String owner, UUID lesson) {
        requireLesson(owner, lesson);
        var quizzes = repository.quizzes(lesson).stream().map(quiz -> new QuizSolution(quiz.id(),
                elements(quiz.questions()).map(q -> {
                    var answer = field(q, "answer", "Answer");
                    var answers = field(answer, "answers", "Answers");
                    return new QuestionSolution(field(q, "order", "Order").asInt(),
                            new Answer(field(answer, "answer", "Answer").asText(null),
                                    answers.isArray() ? answers : JsonNodeFactory.instance.arrayNode()),
                            field(q, "correction", "Correction").asText(""));
                }).toList())).toList();
        return new Solutions(lesson, repository.exerciseSolutions(lesson), quizzes);
    }

    private Course requireCourse(String owner, UUID id) {
        return repository.course(owner, id).orElseThrow(() -> ApiException.notFound("course"));
    }

    private Module requireModule(String owner, UUID id) {
        return repository.module(owner, id).orElseThrow(() -> ApiException.notFound("module"));
    }

    private Lesson requireLesson(String owner, UUID id) {
        return repository.lesson(owner, id).orElseThrow(() -> ApiException.notFound("lesson"));
    }

    private ModuleDetail moduleDetail(String owner, Module module) {
        var lessons = repository.lessons(owner, module.id()).stream().map(this::lessonDetail).toList();
        int duration = lessons.stream().mapToInt(LessonDetail::estimatedDurationMinutes).sum();
        return new ModuleDetail(module.id(), module.courseId(), module.order(), module.title(), module.description(),
                module.keyLearningPoints(), module.createdAt(), module.updatedAt(), duration, lessons,
                !lessons.isEmpty() && lessons.stream().allMatch(LessonDetail::completed));
    }

    private LessonDetail lessonDetail(Lesson lesson) {
        var exercises = repository.exercises(lesson.id());
        var quizzes = repository.quizzes(lesson.id()).stream().map(quiz -> new Quiz(quiz.id(), quiz.lessonId(),
                quiz.type(), quiz.difficulty(), quiz.title(), quiz.objective(), elements(quiz.questions())
                .map(question -> new Question(field(question, "order", "Order").asInt(),
                        field(question, "type", "Type").asText(), field(question, "question", "Question").asText(),
                        elements(field(question, "options", "Options")).map(option -> new Option(
                                field(option, "order", "Order").asInt(), field(option, "text", "Text").asText()))
                                .toList())).toList(), quiz.createdAt(), quiz.updatedAt())).toList();
        boolean structured = !exercises.isEmpty() || !quizzes.isEmpty();
        boolean hasContent = structured || (lesson.contentMarkdown() != null && !lesson.contentMarkdown().isBlank());
        return new LessonDetail(lesson.id(), lesson.moduleId(), lesson.order(), lesson.title(), lesson.type(),
                lesson.estimatedDurationMinutes(), lesson.learningGoal(), lesson.requiresDiagram(),
                lesson.technicalKeywords(), lesson.contentMarkdown(), exercises, quizzes, hasContent, structured,
                hasContent && lesson.completedAt() != null, lesson.completedAt(), lesson.createdAt(), lesson.updatedAt());
    }

    private static java.util.stream.Stream<JsonNode> elements(JsonNode node) {
        return StreamSupport.stream(node.spliterator(), false);
    }

    private static JsonNode field(JsonNode object, String canonical, String historical) {
        return object.has(canonical) ? object.path(canonical) : object.path(historical);
    }
}
