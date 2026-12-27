package com.courseai.api.catalog.service;

import com.courseai.api.catalog.repository.CatalogRepository;

import java.util.List;
import java.util.Objects;
import java.util.UUID;
import java.util.stream.Collectors;

import com.courseai.api.common.http.ApiException;
import com.courseai.api.common.http.PageResponse;
import io.micrometer.core.instrument.MeterRegistry;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import com.courseai.api.catalog.model.CatalogModels.Module;

import static com.courseai.api.catalog.model.CatalogModels.*;

@Service
@Transactional(readOnly = true)
public class CatalogService {

    private static final Logger log = LoggerFactory.getLogger(CatalogService.class);

    private final CatalogRepository repository;
    private final MeterRegistry meters;

    CatalogService(CatalogRepository repository, MeterRegistry meters) {
        this.repository = repository;
        this.meters = meters;
    }

    public PageResponse<Summary> list(String owner, CourseFilter filter) {
        return filter.pagination().result(repository.summaries(owner, filter), repository.count(owner, filter));
    }

    public CourseDetail course(String owner, UUID id) {
        var course = requireCourse(owner, id);
        var summary = course.summary();
        var quizzes = repository.quizzes(owner, id);
        var modules = moduleDetails(repository.modules(owner, id), repository.courseLessons(owner, id), quizzes);
        var quiz = quizOf(quizzes, null);
        boolean completed = quiz != null && quiz.passed();
        return new CourseDetail(summary.id(), summary.requestId(), summary.language(), summary.status(),
                summary.title(), summary.synopsis(), summary.currentLevel(), summary.targetLevel(),
                summary.createdAt(), summary.updatedAt(), course.initialUserPrompt(), course.targetAudience(),
                course.prerequisites(), course.goals(), course.acquiredSkills(),
                modules.stream().mapToInt(ModuleDetail::estimatedMinutes).sum(), summary.progressPercent(), modules,
                quiz, completed);
    }

    @Transactional
    public void delete(String owner, UUID id) {
        if (!repository.deleteCourse(owner, id)) {
            throw ApiException.notFound("course");
        }
    }

    public List<ModuleDetail> modules(String owner, UUID course) {
        requireCourse(owner, course);
        return moduleDetails(repository.modules(owner, course), repository.courseLessons(owner, course),
                repository.quizzes(owner, course));
    }

    public ModuleDetail module(String owner, UUID id) {
        var module = requireModule(owner, id);
        return moduleDetails(List.of(module), repository.lessons(owner, id),
                repository.quizzes(owner, module.courseId())).getFirst();
    }

    public List<LessonDetail> lessons(String owner, UUID module) {
        requireModule(owner, module);
        return repository.lessons(owner, module);
    }

    public LessonDetail lesson(String owner, UUID id) {
        return repository.lesson(owner, id).orElseThrow(() -> ApiException.notFound("lesson"));
    }

    /** The browser refused the MDX of a stored lesson and shows it as plain Markdown. */
    public void recordMarkdownFallback(String owner, UUID id) {
        var lesson = lesson(owner, id);
        meters.counter("courseai.lesson_mdx.fallbacks", "components_version", String.valueOf(lesson.componentsVersion()))
                .increment();
        log.warn("lesson shown as plain Markdown: lesson_id={}", lesson.id());
    }

    private Course requireCourse(String owner, UUID id) {
        return repository.course(owner, id).orElseThrow(() -> ApiException.notFound("course"));
    }

    private Module requireModule(String owner, UUID id) {
        return repository.module(owner, id).orElseThrow(() -> ApiException.notFound("module"));
    }

    private static List<ModuleDetail> moduleDetails(List<Module> modules, List<LessonDetail> lessons,
                                                    List<CatalogRepository.QuizRow> quizzes) {
        var byModule = lessons.stream().collect(Collectors.groupingBy(LessonDetail::moduleId));
        return modules.stream().map(module -> {
            var moduleLessons = byModule.getOrDefault(module.id(), List.of());
            var quiz = quizOf(quizzes, module.id());
            return new ModuleDetail(module.id(), module.courseId(), module.order(), module.title(),
                    module.description(), module.keyLearningPoints(), module.createdAt(), module.updatedAt(),
                    moduleLessons.stream().mapToInt(LessonDetail::estimatedMinutes).sum(), moduleLessons, quiz,
                    quiz != null && quiz.passed());
        }).toList();
    }

    private static QuizState quizOf(List<CatalogRepository.QuizRow> quizzes, UUID module) {
        return quizzes.stream().filter(quiz -> Objects.equals(quiz.moduleId(), module))
                .map(CatalogRepository.QuizRow::state).findFirst().orElse(null);
    }
}
