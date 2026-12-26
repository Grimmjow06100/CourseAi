package com.courseai.api.generation.controller;

import com.courseai.api.generation.service.GenerationQueryService;
import com.courseai.api.generation.service.GenerationService;
import com.courseai.api.generation.service.GenerationTrackingService;

import java.security.Principal;
import java.util.List;
import java.util.UUID;

import com.courseai.api.common.http.PageResponse;
import com.courseai.api.common.http.PageResponse.Pagination;
import jakarta.validation.Valid;
import org.springframework.http.CacheControl;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;
import tools.jackson.databind.JsonNode;

import static com.courseai.api.generation.model.GenerationModels.*;
import static com.courseai.api.generation.service.GenerationService.*;

@RestController
@RequestMapping("/api")
class GenerationController {

    private final GenerationService commands;
    private final GenerationQueryService queries;
    private final GenerationTrackingService tracking;

    GenerationController(GenerationService commands, GenerationQueryService queries, GenerationTrackingService tracking) {
        this.commands = commands;
        this.queries = queries;
        this.tracking = tracking;
    }

    @GetMapping("/generations")
    PageResponse<GenerationQueryService.Summary> requests(Principal user, @RequestParam(defaultValue = "") String status,
            @RequestParam(defaultValue = "1") int page, @RequestParam(defaultValue = "20") int pageSize) {
        return queries.list(user.getName(), status, new Pagination(page, pageSize));
    }

    @PostMapping("/generations")
    @ResponseStatus(HttpStatus.ACCEPTED)
    Started start(Principal user, @Valid @RequestBody Start input,
                  @RequestHeader(name = "Idempotency-Key", required = false) String key) {
        return commands.start(user.getName(), input, key);
    }

    @PostMapping("/generations/{id}/requirements/answers")
    @ResponseStatus(HttpStatus.ACCEPTED)
    Started answers(Principal user, @PathVariable UUID id, @Valid @RequestBody Answers input) {
        return commands.submit(user.getName(), id, input);
    }

    @PostMapping("/generations/{id}/requirements/confirm")
    @ResponseStatus(HttpStatus.ACCEPTED)
    Started confirm(Principal user, @PathVariable UUID id, @Valid @RequestBody Confirmation input) {
        return commands.confirm(user.getName(), id, input);
    }

    @PostMapping("/generations/{id}/requirements/cancel")
    @ResponseStatus(HttpStatus.NO_CONTENT)
    void cancel(Principal user, @PathVariable UUID id) {
        commands.cancel(user.getName(), id);
    }

    @PostMapping("/generations/{id}/structure")
    @ResponseStatus(HttpStatus.ACCEPTED)
    Started structure(Principal user, @PathVariable UUID id) {
        return commands.architecture(user.getName(), id, false);
    }

    @PostMapping("/generations/{id}/structure/retry")
    @ResponseStatus(HttpStatus.ACCEPTED)
    Started retryStructure(Principal user, @PathVariable UUID id) {
        return commands.architecture(user.getName(), id, true);
    }

    @PostMapping("/generations/lessons/{id}/content")
    @ResponseStatus(HttpStatus.ACCEPTED)
    Started lesson(Principal user, @PathVariable UUID id) {
        return commands.targeted(user.getName(), Kind.lesson_content, id);
    }

    @PostMapping("/generations/modules/{id}/contents")
    @ResponseStatus(HttpStatus.ACCEPTED)
    Started module(Principal user, @PathVariable UUID id) {
        return commands.targeted(user.getName(), Kind.module_content, id);
    }

    @GetMapping("/generations/{id}/jobs")
    List<GenerationQueryService.JobView> jobs(Principal user, @PathVariable UUID id) {
        return queries.jobs(user.getName(), id);
    }

    @GetMapping("/generation-jobs/{id}")
    GenerationQueryService.JobView job(Principal user, @PathVariable UUID id) {
        return queries.job(user.getName(), id);
    }

    @GetMapping("/generations/{id}/status")
    GenerationQueryService.Status status(Principal user, @PathVariable UUID id) {
        return queries.status(user.getName(), id);
    }

    @GetMapping("/generations/{id}/result")
    GenerationQueryService.Result result(Principal user, @PathVariable UUID id) {
        return queries.result(user.getName(), id);
    }

    @PostMapping("/generations/{id}/retry")
    @ResponseStatus(HttpStatus.ACCEPTED)
    Started retry(Principal user, @PathVariable UUID id) {
        return commands.retry(user.getName(), id);
    }

    @DeleteMapping("/generations/{id}")
    @ResponseStatus(HttpStatus.NO_CONTENT)
    void delete(Principal user, @PathVariable UUID id) {
        commands.delete(user.getName(), id);
    }

    @GetMapping("/generations/{id}/tracking")
    ResponseEntity<JsonNode> tracking(Principal user, @PathVariable UUID id) {
        return ResponseEntity.ok().cacheControl(CacheControl.noStore().cachePrivate()).body(tracking.snapshot(user.getName(), id));
    }

    @GetMapping("/generations/{id}/events")
    ResponseEntity<GenerationTrackingService.EventPage> events(Principal user, @PathVariable UUID id,
            @RequestParam(defaultValue = "0") long cursor, @RequestParam(defaultValue = "30") int limit) {
        return ResponseEntity.ok().cacheControl(CacheControl.noStore().cachePrivate())
                .body(tracking.events(user.getName(), id, cursor, limit));
    }

    @PostMapping("/generations/{id}/jobs/{jobId}/retry")
    @ResponseStatus(HttpStatus.ACCEPTED)
    RetryOutcome retryJob(Principal user, @PathVariable UUID id, @PathVariable UUID jobId,
            @Valid @RequestBody OperationVersion body, @RequestHeader(name = "Idempotency-Key", required = false) String key) {
        return commands.retryOperations(user.getName(), id, List.of(new Operation(jobId, body.operationVersion())), key);
    }

    @PostMapping("/generations/{id}/retry-failed")
    @ResponseStatus(HttpStatus.ACCEPTED)
    RetryOutcome retryFailed(Principal user, @PathVariable UUID id, @Valid @RequestBody RetryOperations body,
            @RequestHeader(name = "Idempotency-Key", required = false) String key) {
        return commands.retryOperations(user.getName(), id, body.operations(), key);
    }
}
