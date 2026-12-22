package com.courseai.api.generation.service;

import com.courseai.api.generation.config.GenerationProperties;
import com.courseai.api.generation.repository.GenerationRepository;
import com.courseai.api.generation.model.TargetBriefJson;

import java.time.Instant;
import java.util.HashMap;
import java.util.HashSet;
import java.util.Set;
import java.util.UUID;

import com.courseai.api.common.http.ApiException;
import org.springframework.http.HttpStatus;
import org.springframework.stereotype.Service;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.node.ObjectNode;

import static com.courseai.api.generation.model.GenerationJson.*;
import static com.courseai.api.generation.model.GenerationModels.*;

@Service
public class RequirementsWorkflow {

    public static final class Expired extends ApiException {
        Expired() {
            super(HttpStatus.CONFLICT, "requirements_expired", "requirements collection has expired");
        }
    }

    private final GenerationRepository repository;
    private final GenerationProperties.Requirements limits;

    RequirementsWorkflow(GenerationRepository repository, GenerationProperties properties) {
        this.repository = repository;
        this.limits = properties.requirements();
    }

    public void initialize(Request request) {
        var id = UUID.randomUUID();
        var now = Instant.now().toString();
        var policy = NODES.objectNode().put("version", "v2").put("unlimitedCollection", !limits.limitsEnabled())
                .put("maxForms", limits.maxForms()).put("maxQuestionsPerForm", limits.maxQuestionsPerForm())
                .put("maxQuestionsTotal", limits.maxQuestionsTotal())
                .put("maxRequiredQuestionsTotal", limits.maxRequiredQuestions())
                .put("maxOptionalQuestionsTotal", limits.maxOptionalQuestions())
                .put("maxAgentTurns", limits.maxAnalyses()).put("maxCollectionTime", limits.maxCollectionTime().toNanos())
                .put("maxDependencyDepth", 2).put("maxOptionsPerQuestion", 5)
                .put("maxQuestionLength", 300).put("maxOptionLength", 150).put("maxAnswerLength", 2000);
        var data = NODES.objectNode().put("id", id.toString()).put("requestId", request.id().toString())
                .put("version", 1).put("status", RequirementsStatus.collecting.name()).put("createdAt", now).put("updatedAt", now);
        data.set("policy", policy);
        data.set("usage", NODES.objectNode().put("startedAt", now).put("lastActivityAt", now));
        data.set("draftBrief", NODES.objectNode());
        repository.saveSession(new Session(id, request.id(), 1, RequirementsStatus.collecting, data));
    }

    public Session current(UUID request) {
        var session = repository.session(request);
        if (session == null) {
            throw ApiException.conflict("generation_analysis_required", "generation requirements are unavailable");
        }
        return session;
    }

    public void submit(Session session, Answers submission) {
        requireVersion(session, submission.requirementsVersion());
        var data = copy(session.payload());
        var round = copy(field(data, "currentRound"));
        if (session.status() != RequirementsStatus.awaiting_answer || !submission.roundId().toString().equals(value(round, "id"))) {
            throw ApiException.conflict("generation_not_awaiting_requirements", "questionnaire is no longer active");
        }
        requireUnexpired(session);
        var answers = new HashMap<String, Answer>();
        for (var answer : submission.answers()) {
            if (answers.putIfAbsent(answer.questionId(), answer) != null) {
                throw ApiException.badRequest("duplicate questionnaire answer");
            }
        }
        var previous = array(data, "answers");
        var usage = copy(field(data, "usage"));
        var resolved = new HashMap<String, Answer>();
        for (var question : array(round, "questions")) {
            var key = value(question, "id");
            var answer = answers.remove(key);
            boolean visible = visible(question, resolved);
            if (answer == null) {
                if (visible && field(question, "required").asBoolean()) {
                    throw ApiException.badRequest("missing required questionnaire answer");
                }
                continue;
            }
            if (!visible || !validAnswer(question, answer)) {
                throw ApiException.badRequest("invalid questionnaire answer");
            }
            resolved.put(key, answer);
            previous.add(answerNode(submission.roundId(), answer));
        }
        if (!answers.isEmpty()) {
            throw ApiException.badRequest("unknown questionnaire answer");
        }
        var now = Instant.now().toString();
        round.put("status", "answered").put("answeredAt", now);
        var rounds = array(data, "rounds");
        rounds.set(rounds.size() - 1, round);
        data.set("rounds", rounds);
        data.set("currentRound", round);
        data.set("answers", previous);
        data.put("lastAnswerSubmittedAt", now);
        usage.put("questionsAnswered", previous.size()).put("lastActivityAt", now);
        data.set("usage", usage);
        save(session, data, RequirementsStatus.collecting);
    }

    public JsonNode confirm(Session session, int version) {
        requireVersion(session, version);
        requireUnexpired(session);
        if (session.status() != RequirementsStatus.ready_for_confirmation) {
            throw ApiException.conflict("requirements_confirmation_required", "requirements are incomplete");
        }
        var data = copy(session.payload());
        var brief = TargetBriefJson.confirmed(field(data, "draftBrief"), field(data, "assumptions"),
                field(data, "conflicts"), Instant.now().toString());
        data.put("stopReason", "user_confirmed");
        finishUsage(data);
        save(session, data, RequirementsStatus.completed);
        return brief;
    }

    public RequirementsStatus apply(Request request, Session session, JsonNode output) {
        if (session.status() != RequirementsStatus.collecting) {
            throw new IllegalStateException("analysis result for a closed requirements turn");
        }
        var data = copy(session.payload());
        var usage = copy(field(data, "usage"));
        var policy = field(data, "policy");
        var now = Instant.now().toString();
        String decision = value(output, "decision");
        if (!Set.of("ask_questions", "ready_for_confirmation", "out_of_scope").contains(decision)) {
            throw new IllegalArgumentException("invalid analysis decision");
        }
        var analysisId = UUID.randomUUID();
        int version = repository.latestAnalysis(request.id()).map(Analysis::version).orElse(0) + 1;
        var analysis = NODES.objectNode().put("id", analysisId.toString()).put("requestId", request.id().toString())
                .put("version", version).put("basedOnRequirementsVersion", session.version()).put("decision", decision)
                .put("completedAt", now).put("promptVersion", value(output, "promptVersion"));
        for (var field : Set.of("fieldsToClarify", "outOfScopeReason", "warningMessage", "proposedChanges")) {
            analysis.set(field, orNull(field(output, field)));
        }
        var raw = field(output, "raw");
        repository.saveAnalysis(request.id(), session.version(), new Analysis(analysisId, version, decision, analysis),
                raw.isMissingNode() ? analysis : raw, value(output, "promptVersion"));
        data.put("latestAnalysisId", analysisId.toString());
        var update = field(output, "update");
        data.set("draftBrief", TargetBriefJson.draft(field(data, "draftBrief"), field(update, "draftBrief"),
                field(output, "proposedChanges"), now));
        for (var key : Set.of("missingRequiredFields", "assumptions", "conflicts")) {
            data.set(key, orNull(field(update, key)));
        }
        int agentTurns = field(usage, "agentTurns").asInt() + 1;
        usage.put("agentTurns", agentTurns).put("lastActivityAt", now);
        data.set("usage", usage);
        if ("out_of_scope".equals(decision)) {
            data.put("stopReason", "out_of_scope");
            finishUsage(data);
            save(session, data, RequirementsStatus.out_of_scope);
            return RequirementsStatus.out_of_scope;
        }
        if ("ready_for_confirmation".equals(decision)) {
            if (!array(update, "missingRequiredFields").isEmpty()
                    || array(update, "conflicts").valueStream().anyMatch(c -> !field(c, "resolved").asBoolean())) {
                throw new IllegalArgumentException("analysis cannot confirm an unresolved brief");
            }
            data.put("stopReason", "brief_complete");
            save(session, data, RequirementsStatus.ready_for_confirmation);
            return RequirementsStatus.ready_for_confirmation;
        }
        var draft = field(output, "questionnaire");
        var questions = array(draft, "questions");
        var asked = array(data, "askedQuestionIds");
        var rounds = array(data, "rounds");
        int required = (int) questions.valueStream().filter(q -> field(q, "required").asBoolean()).count();
        int optional = questions.size() - required;
        if (!field(policy, "unlimitedCollection").asBoolean()) {
            String reason = limitReached(policy, usage, questions.size(), required, optional);
            if (reason != null) {
                data.put("stopReason", reason);
                finishUsage(data);
                save(session, data, RequirementsStatus.exhausted);
                return RequirementsStatus.exhausted;
            }
        }
        var id = UUID.randomUUID().toString();
        var round = NODES.objectNode().put("id", id).put("requestId", request.id().toString())
                .put("sourceAnalysisId", analysisId.toString()).put("sequence", rounds.size() + 1)
                .put("version", field(draft, "version").asInt()).put("status", "awaiting_answer")
                .put("createdAt", now).put("promptVersion", value(draft, "promptVersion"))
                .put("rawOutput", value(draft, "rawOutput"));
        var seen = new HashSet<>(strings(asked));
        if (questions.isEmpty()) {
            throw new IllegalArgumentException("analysis did not provide a questionnaire");
        }
        for (var question : questions) {
            var questionId = value(question, "id");
            if (questionId.isBlank() || !seen.add(questionId)) {
                throw new IllegalArgumentException("invalid or duplicate questionnaire question");
            }
            asked.add(questionId);
        }
        round.set("questions", questions);
        rounds.add(round);
        data.set("rounds", rounds);
        data.set("currentRound", round);
        data.set("askedQuestionIds", asked);
        usage.put("formsGenerated", rounds.size()).put("questionsGenerated", asked.size())
                .put("requiredGenerated", field(usage, "requiredGenerated").asInt() + required)
                .put("optionalGenerated", field(usage, "optionalGenerated").asInt() + optional);
        save(session, data, RequirementsStatus.awaiting_answer);
        return RequirementsStatus.awaiting_answer;
    }

    public void fail(Session session) {
        var data = copy(session.payload());
        finishUsage(data);
        save(session, data, RequirementsStatus.failed);
    }

    public void reopen(Session session) {
        var data = copy(session.payload());
        var usage = copy(field(data, "usage"));
        usage.remove("completedAt");
        data.set("usage", usage);
        data.remove("stopReason");
        save(session, data, RequirementsStatus.collecting);
    }

    private String limitReached(JsonNode policy, JsonNode usage, int questions, int required, int optional) {
        if (field(usage, "agentTurns").asInt() >= field(policy, "maxAgentTurns").asInt()) {
            return "max_agent_turns_reached";
        }
        if (field(usage, "formsGenerated").asInt() >= field(policy, "maxForms").asInt()) {
            return "max_forms_reached";
        }
        if (questions > field(policy, "maxQuestionsPerForm").asInt()
                || questions + field(usage, "questionsGenerated").asInt() > field(policy, "maxQuestionsTotal").asInt()
                || required + field(usage, "requiredGenerated").asInt() > field(policy, "maxRequiredQuestionsTotal").asInt()
                || optional + field(usage, "optionalGenerated").asInt() > field(policy, "maxOptionalQuestionsTotal").asInt()) {
            return "max_questions_reached";
        }
        return null;
    }

    private void save(Session session, ObjectNode data, RequirementsStatus status) {
        int version = session.version() + 1;
        data.put("version", version).put("status", status.name()).put("updatedAt", Instant.now().toString());
        repository.saveSession(new Session(session.id(), session.requestId(), version, status, data));
    }

    private static void finishUsage(ObjectNode data) {
        var usage = copy(field(data, "usage"));
        var now = Instant.now().toString();
        usage.put("completedAt", now).put("lastActivityAt", now);
        data.set("usage", usage);
    }

    private static void requireVersion(Session session, int version) {
        if (session.version() != version) {
            throw ApiException.conflict("requirements_version_conflict", "requirements version has changed");
        }
    }

    private void requireUnexpired(Session session) {
        var policy = field(session.payload(), "policy");
        var usage = field(session.payload(), "usage");
        if (!field(policy, "unlimitedCollection").asBoolean()
                && Instant.now().isAfter(Instant.parse(value(usage, "startedAt"))
                        .plusNanos(field(policy, "maxCollectionTime").asLong()))) {
            var data = copy(session.payload());
            var round = copy(field(data, "currentRound"));
            if ("awaiting_answer".equals(value(round, "status"))) {
                var rounds = array(data, "rounds");
                round.put("status", "expired");
                rounds.set(rounds.size() - 1, round);
                data.set("rounds", rounds);
                data.set("currentRound", round);
            }
            data.put("stopReason", "timeout");
            finishUsage(data);
            save(session, data, RequirementsStatus.exhausted);
            repository.transition(session.requestId(), PipelineStatus.failed, "requirements", "requirements collection has expired");
            throw new Expired();
        }
    }

    private static boolean visible(JsonNode question, java.util.Map<String, Answer> answers) {
        var condition = field(question, "dependsOn");
        if (condition.isMissingNode() || condition.isNull()) {
            return true;
        }
        var previous = answers.get(value(condition, "questionId"));
        if (previous == null) {
            return false;
        }
        var allowed = strings(array(condition, "allowedValues"));
        return previous.selectedValues() != null && previous.selectedValues().stream().anyMatch(allowed::contains)
                || previous.booleanValue() != null && allowed.contains(previous.booleanValue().toString());
    }

    private static boolean validAnswer(JsonNode question, Answer answer) {
        var selected = answer.selectedValues();
        int populated = (selected != null && !selected.isEmpty() ? 1 : 0) + (answer.text() != null ? 1 : 0)
                + (answer.number() != null ? 1 : 0) + (answer.durationMinutes() != null ? 1 : 0)
                + (answer.booleanValue() != null ? 1 : 0);
        if (populated != 1) {
            return false;
        }
        return switch (value(question, "type")) {
            case "single_choice", "multi_choice" -> selected != null && !selected.isEmpty()
                    && selected.size() <= Math.max(1, field(question, "maxAnswers").asInt())
                    && new HashSet<>(selected).size() == selected.size()
                    && selected.stream().allMatch(item -> array(question, "options").valueStream()
                            .anyMatch(option -> value(option, "value").equals(item)));
            case "free_text" -> answer.text() != null && !answer.text().isBlank()
                    && answer.text().strip().length() <= field(question, "maxLength").asInt(2000);
            case "duration" -> answer.durationMinutes() != null && answer.durationMinutes() > 0;
            case "number" -> answer.number() != null;
            case "boolean" -> answer.booleanValue() != null;
            default -> false;
        };
    }

    private static ObjectNode answerNode(UUID round, Answer answer) {
        var data = NODES.objectNode().put("roundId", round.toString()).put("questionId", answer.questionId());
        var values = data.putArray("selectedValues");
        if (answer.selectedValues() != null) {
            answer.selectedValues().forEach(values::add);
        }
        data.put("text", answer.text()).put("number", answer.number()).put("durationMinutes", answer.durationMinutes())
                .put("boolean", answer.booleanValue());
        return data;
    }
}
