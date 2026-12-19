package com.courseai.api.catalog.controller;

import com.courseai.api.catalog.service.CatalogService;

import java.security.Principal;
import java.util.List;
import java.util.UUID;

import com.courseai.api.common.http.PageResponse;
import com.courseai.api.common.http.PageResponse.Pagination;
import org.springframework.http.HttpStatus;
import org.springframework.web.bind.annotation.*;

import static com.courseai.api.catalog.model.CatalogModels.*;

@RestController
@RequestMapping("/api")
class CatalogController {

    private final CatalogService catalog;

    CatalogController(CatalogService catalog) {
        this.catalog = catalog;
    }

    @GetMapping("/courses")
    PageResponse<Summary> courses(Principal user, @RequestParam(defaultValue = "") String search,
            @RequestParam(defaultValue = "") String language, @RequestParam(defaultValue = "") String status,
            @RequestParam(defaultValue = "") String orderBy, @RequestParam(defaultValue = "") String orderDirection,
            @RequestParam(defaultValue = "1") int page, @RequestParam(defaultValue = "20") int pageSize) {
        return catalog.list(user.getName(), CourseFilter.parse(search, language, status, orderBy, orderDirection,
                new Pagination(page, pageSize)));
    }

    @GetMapping("/courses/{id}")
    CourseDetail course(Principal user, @PathVariable UUID id) {
        return catalog.course(user.getName(), id);
    }

    @DeleteMapping("/courses/{id}")
    @ResponseStatus(HttpStatus.NO_CONTENT)
    void delete(Principal user, @PathVariable UUID id) {
        catalog.delete(user.getName(), id);
    }

    @GetMapping("/courses/{id}/modules")
    List<ModuleDetail> modules(Principal user, @PathVariable UUID id) {
        return catalog.modules(user.getName(), id);
    }

    @GetMapping("/modules/{id}")
    ModuleDetail module(Principal user, @PathVariable UUID id) {
        return catalog.module(user.getName(), id);
    }

    @GetMapping("/modules/{id}/lessons")
    List<LessonDetail> lessons(Principal user, @PathVariable UUID id) {
        return catalog.lessons(user.getName(), id);
    }

    @GetMapping("/lessons/{id}")
    LessonDetail lesson(Principal user, @PathVariable UUID id) {
        return catalog.lesson(user.getName(), id);
    }

    @PostMapping("/lessons/{id}/complete")
    LessonDetail complete(Principal user, @PathVariable UUID id) {
        return catalog.complete(user.getName(), id);
    }

    @GetMapping("/lessons/{id}/solutions")
    Solutions solutions(Principal user, @PathVariable UUID id) {
        return catalog.solutions(user.getName(), id);
    }
}
