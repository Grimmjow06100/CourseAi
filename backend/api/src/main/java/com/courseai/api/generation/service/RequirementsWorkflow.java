package com.courseai.api.generation.service;

import com.courseai.api.generation.config.GenerationProperties;
import com.courseai.api.generation.model.BriefOverrides;
import com.courseai.api.generation.model.TargetBriefJson;
import com.courseai.api.generation.repository.GenerationRepository;

import java.time.Instant;
import java.util.HashMap;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.UUID;

import com.courseai.api.common.http.ApiException;
import org.springframework.stereotype.Service;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.node.ArrayNode;
import tools.jackson.databind.node.ObjectNode;

import static com.courseai.api.generation.model.GenerationJson.*;
import static com.courseai.api.generation.model.GenerationModels.*;

/**
 * Collects the requirements of one request: a draft with at most one questionnaire, one submission, a finalization,
 * then the confirmation of the learner. The bounds are frozen in the session when the request is created.
 */
@Service
public class RequirementsWorkflow {

    /** Option values the worker reserves for "no preference", see neutralOptions in the worker vocabulary. */
    static final Set<String> NEUTRAL_OPTIONS = Set.of("no_preference", "unknown", "none");

    private final GenerationRepository repository;
    private final JsonNode policy;

    RequirementsWorkflow(GenerationRepository repository, GenerationProperties properties) {
        this.repository = repository;
        var limits = properties.requirements();
        this.policy = NODES.objectNode().put("maxRootQuestions", limits.maxRootQuestions())
                .put("maxQuestions", limits.maxQuestions()).put("maxDependencyDepth", limits.maxDependencyDepth())
                .put("maxOptionsPerQuestion", limits.maxOptionsPerQuestion())
                .put("maxQuestionLength", limits.maxQuestionLength()).put("maxOptionLength", limits.maxOptionLength());
    }

    public void initialize(Request request) {
        var data = NODES.objectNode();
        data.set("policy", policy);
        repository.saveSession(new Session(UUID.randomUUID(), request.id(), 1, RequirementsStatus.analyzing, data));
    }

    public Session current(UUID request) {
        var session = repository.session(request);
        if (session == null) {
            throw ApiException.conflict("generation_analysis_required", "generation requirements are unavailable");
        }
        return session;
    }

    /** Input of the brief computation that the session waits for. */
    public JsonNode input(Request request, Kind kind) {
        var data = current(request.id()).payload();
        var input = NODES.objectNode().put("initialUserPrompt", request.prompt());
        if (kind == Kind.brief_questionnaire) {
            input.set("policy", field(data, "policy"));
            return input;
        }
        for (var name : List.of("draftBrief", "questionnaire", "answers")) {
            input.set(name, field(data, name));
        }
        return input;
    }

    /** Reports whether these answers were already accepted, for a client that repeats its submission. */
    public boolean alreadySubmitted(Session session, Answers submission) {
        return session.status() == RequirementsStatus.finalizing
                && session.version() - 1 == submission.requirementsVersion()
                && field(session.payload(), "answers").equals(answerNodes(submission.answers()));
    }

    /** Stores the only submission of the questionnaire. */
    public void submit(Session session, Answers submission) {
        requireVersion(session, submission.requirementsVersion());
        if (session.status() != RequirementsStatus.awaiting_answer) {
            throw ApiException.conflict("generation_not_awaiting_requirements", "questionnaire is no longer active");
        }
        var data = copy(session.payload());
        var answers = new HashMap<String, Answer>();
        for (var answer : submission.answers()) {
            if (answers.putIfAbsent(answer.questionId(), answer) != null) {
                throw ApiException.badRequest("duplicate questionnaire answer");
            }
        }
        var accepted = new HashMap<String, Answer>();
        var levels = new HashMap<String, String>();
        for (var question : array(field(data, "questionnaire"), "questions")) {
            var id = value(question, "id");
            var answer = answers.remove(id);
            boolean visible = visible(question, accepted);
            if (answer == null) {
                if (visible && field(question, "required").asBoolean()) {
                    throw ApiException.badRequest("missing required questionnaire answer");
                }
                continue;
            }
            if (!visible || !validAnswer(question, answer)) {
                throw ApiException.badRequest("invalid questionnaire answer");
            }
            accepted.put(id, answer);
            if (answer.booleanValue() == null) {
                array(question, "targetFields").forEach(path -> levels.put(path.asString(), answer.selectedValues().getFirst()));
            }
        }
        if (!answers.isEmpty()) {
            throw ApiException.badRequest("unknown questionnaire answer");
        }
        BriefOverrides.requireOrderedLevels(levels.get("currentLevel"), levels.get("targetLevel"));
        data.set("answers", answerNodes(submission.answers()));
        save(session, data, RequirementsStatus.finalizing);
    }

    public JsonNode confirm(Session session, Confirmation input) {
        requireVersion(session, input.requirementsVersion());
        if (session.status() != RequirementsStatus.ready_for_confirmation) {
            throw ApiException.conflict("requirements_confirmation_required", "requirements are incomplete");
        }
        var data = copy(session.payload());
        var now = Instant.now().toString();
        var overrides = input.overrides() == null ? List.<BriefOverride>of() : input.overrides();
        // The learner replaced these assumptions with a decision.
        var corrected = overrides.stream().map(BriefOverride::fieldPath).toList();
        var assumptions = NODES.arrayNode();
        array(data, "assumptions").valueStream().filter(item -> !corrected.contains(value(item, "field")))
                .forEach(assumptions::add);
        var brief = TargetBriefJson.confirmed(field(data, "draftBrief"), assumptions, field(data, "conflicts"), now);
        BriefOverrides.apply(brief, overrides, now);
        save(session, data, RequirementsStatus.completed);
        return brief;
    }

    /** Applies the first computation: a questionnaire, a complete brief or a refusal. */
    public RequirementsStatus applyQuestionnaire(Request request, Session session, JsonNode output) {
        requireStatus(session, RequirementsStatus.analyzing);
        var data = draft(request, session, output);
        return switch (value(output, "decision")) {
            case "ask_questions" -> {
                var questions = array(field(output, "questionnaire"), "questions");
                var ids = new HashSet<String>();
                if (questions.isEmpty() || !questions.valueStream()
                        .allMatch(question -> !value(question, "id").isBlank() && ids.add(value(question, "id")))) {
                    throw new IllegalArgumentException("invalid questionnaire");
                }
                data.putObject("questionnaire").set("questions", questions);
                yield save(session, data, RequirementsStatus.awaiting_answer);
            }
            case "ready_for_confirmation" -> save(session, data, RequirementsStatus.ready_for_confirmation);
            default -> save(session, data, RequirementsStatus.out_of_scope);
        };
    }

    /** Applies the second computation. It never asks another question. */
    public RequirementsStatus applyFinal(Request request, Session session, JsonNode output) {
        requireStatus(session, RequirementsStatus.finalizing);
        if ("ask_questions".equals(value(output, "decision"))) {
            throw new IllegalArgumentException("the finalization cannot ask questions");
        }
        var data = draft(request, session, output);
        return save(session, data, "out_of_scope".equals(value(output, "decision"))
                ? RequirementsStatus.out_of_scope : RequirementsStatus.ready_for_confirmation);
    }

    public void fail(Session session) {
        save(session, copy(session.payload()), RequirementsStatus.failed);
    }

    public void cancel(Session session) {
        save(session, copy(session.payload()), RequirementsStatus.cancelled);
    }

    /** Resumes a failed collection where it stopped and returns the computation to run. */
    public Kind reopen(Session session) {
        boolean answered = field(session.payload(), "answers") instanceof ArrayNode;
        save(session, copy(session.payload()), answered ? RequirementsStatus.finalizing : RequirementsStatus.analyzing);
        return answered ? Kind.brief_finalize : Kind.brief_questionnaire;
    }

    /** Records the analysis and returns the session document with its new draft. */
    private ObjectNode draft(Request request, Session session, JsonNode output) {
        var decision = value(output, "decision");
        if (!Set.of("ask_questions", "ready_for_confirmation", "out_of_scope").contains(decision)) {
            throw new IllegalArgumentException("invalid analysis decision");
        }
        var conflicts = array(output, "conflicts");
        if ("ready_for_confirmation".equals(decision)
                && conflicts.valueStream().anyMatch(conflict -> !field(conflict, "resolved").asBoolean())) {
            throw new IllegalArgumentException("analysis cannot confirm an unresolved brief");
        }
        int version = repository.latestAnalysis(request.id()).map(Analysis::version).orElse(0) + 1;
        var analysis = NODES.objectNode();
        for (var name : List.of("outOfScopeReason", "warningMessage")) {
            analysis.set(name, orNull(field(output, name)));
        }
        repository.saveAnalysis(request.id(), session.version(), new Analysis(UUID.randomUUID(), version, decision, analysis),
                orNull(field(output, "raw")), value(output, "promptVersion"));
        var data = copy(session.payload());
        data.set("draftBrief", TargetBriefJson.draft(field(data, "draftBrief"), field(output, "draftBrief"),
                field(output, "deductions"), Instant.now().toString()));
        data.set("assumptions", array(output, "assumptions"));
        data.set("conflicts", conflicts);
        return data;
    }

    private RequirementsStatus save(Session session, ObjectNode data, RequirementsStatus status) {
        repository.saveSession(new Session(session.id(), session.requestId(), session.version() + 1, status, data));
        return status;
    }

    private static void requireStatus(Session session, RequirementsStatus status) {
        if (session.status() != status) {
            throw new IllegalStateException("brief result for a session that is " + session.status());
        }
    }

    private static void requireVersion(Session session, int version) {
        if (session.version() != version) {
            throw ApiException.conflict("requirements_version_conflict", "requirements version has changed");
        }
    }

    private static boolean visible(JsonNode question, Map<String, Answer> answers) {
        var condition = field(question, "dependsOn");
        if (condition.isMissingNode() || condition.isNull()) {
            return true;
        }
        var previous = answers.get(value(condition, "questionId"));
        if (previous == null) {
            return false;
        }
        var allowed = strings(array(condition, "allowedValues"));
        return previous.booleanValue() != null ? allowed.contains(previous.booleanValue().toString())
                : previous.selectedValues().stream().anyMatch(allowed::contains);
    }

    private static boolean validAnswer(JsonNode question, Answer answer) {
        var selected = answer.selectedValues() == null ? List.<String>of() : answer.selectedValues();
        var type = value(question, "type");
        if ("boolean".equals(type)) {
            return answer.booleanValue() != null && selected.isEmpty();
        }
        var options = array(question, "options").valueStream().map(option -> value(option, "value")).toList();
        int maximum = "single_choice".equals(type) ? 1 : field(question, "maxAnswers").asInt();
        return answer.booleanValue() == null && !selected.isEmpty()
                && selected.size() <= (maximum > 0 ? maximum : options.size())
                && new HashSet<>(selected).size() == selected.size() && options.containsAll(selected)
                && (selected.size() == 1 || selected.stream().noneMatch(NEUTRAL_OPTIONS::contains));
    }

    private static ArrayNode answerNodes(List<Answer> answers) {
        var result = NODES.arrayNode();
        for (var answer : answers) {
            var node = result.addObject().put("questionId", answer.questionId());
            var values = node.putArray("selectedValues");
            if (answer.selectedValues() != null) {
                answer.selectedValues().forEach(values::add);
            }
            node.put("boolean", answer.booleanValue());
        }
        return result;
    }
}
