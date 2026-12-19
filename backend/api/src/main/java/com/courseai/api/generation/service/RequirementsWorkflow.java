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
        var policy = NODES.objectNode().put("Version", "v2").put("UnlimitedCollection", !limits.limitsEnabled())
                .put("MaxForms", limits.maxForms()).put("MaxQuestionsPerForm", limits.maxQuestionsPerForm())
                .put("MaxQuestionsTotal", limits.maxQuestionsTotal())
                .put("MaxRequiredQuestionsTotal", limits.maxRequiredQuestions())
                .put("MaxOptionalQuestionsTotal", limits.maxOptionalQuestions())
                .put("MaxAgentTurns", limits.maxAnalyses()).put("MaxCollectionTime", limits.maxCollectionTime().toNanos())
                .put("MaxDependencyDepth", 2).put("MaxOptionsPerQuestion", 5)
                .put("MaxQuestionLength", 300).put("MaxOptionLength", 150).put("MaxAnswerLength", 2000);
        var data = NODES.objectNode().put("ID", id.toString()).put("RequestID", request.id().toString())
                .put("Version", 1).put("Status", "collecting").put("CreatedAt", now).put("UpdatedAt", now);
        data.set("Policy", policy);
        data.set("Usage", NODES.objectNode().put("StartedAt", now).put("LastActivityAt", now));
        data.set("DraftBrief", NODES.objectNode());
        repository.saveSession(new Session(id, request.id(), 1, "collecting", data));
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
        var round = copy(field(data, "CurrentRound"));
        if (!"awaiting_answer".equals(session.status()) || !submission.roundId().toString().equals(value(round, "ID"))) {
            throw ApiException.conflict("generation_not_awaiting_requirements", "questionnaire is no longer active");
        }
        requireUnexpired(session);
        var answers = new HashMap<String, Answer>();
        for (var answer : submission.answers()) {
            if (answers.putIfAbsent(answer.questionId(), answer) != null) {
                throw ApiException.badRequest("duplicate questionnaire answer");
            }
        }
        var previous = array(data, "Answers");
        var usage = copy(field(data, "Usage"));
        var resolved = new HashMap<String, Answer>();
        for (var question : array(round, "Questions")) {
            var key = value(question, "ID");
            var answer = answers.remove(key);
            boolean visible = visible(question, resolved);
            if (answer == null) {
                if (visible && field(question, "Required").asBoolean()) {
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
        round.put("Status", "answered").put("AnsweredAt", now);
        var rounds = array(data, "Rounds");
        rounds.set(rounds.size() - 1, round);
        data.set("Rounds", rounds);
        data.set("CurrentRound", round);
        data.set("Answers", previous);
        data.put("LastAnswerSubmittedAt", now);
        usage.put("QuestionsAnswered", previous.size()).put("LastActivityAt", now);
        data.set("Usage", usage);
        save(session, data, "collecting");
    }

    public JsonNode confirm(Session session, int version) {
        requireVersion(session, version);
        requireUnexpired(session);
        if (!"ready_for_confirmation".equals(session.status())) {
            throw ApiException.conflict("requirements_confirmation_required", "requirements are incomplete");
        }
        var data = copy(session.payload());
        var brief = TargetBriefJson.confirmed(field(data, "DraftBrief"), field(data, "Assumptions"),
                field(data, "Conflicts"), Instant.now().toString());
        data.put("StopReason", "user_confirmed");
        finishUsage(data);
        save(session, data, "completed");
        return brief;
    }

    public String apply(Request request, Session session, JsonNode output) {
        if (!"collecting".equals(session.status())) {
            throw new IllegalStateException("analysis result for a closed requirements turn");
        }
        var data = copy(session.payload());
        var usage = copy(field(data, "Usage"));
        var policy = field(data, "Policy");
        var now = Instant.now().toString();
        String decision = value(output, "Decision");
        if (!Set.of("ask_questions", "ready_for_confirmation", "out_of_scope").contains(decision)) {
            throw new IllegalArgumentException("invalid analysis decision");
        }
        var analysisId = UUID.randomUUID();
        int version = repository.latestAnalysis(request.id()).map(Analysis::version).orElse(0) + 1;
        var analysis = NODES.objectNode().put("ID", analysisId.toString()).put("RequestID", request.id().toString())
                .put("Version", version).put("BasedOnRequirementsVersion", session.version()).put("Decision", decision)
                .put("CompletedAt", now).put("PromptVersion", value(output, "PromptVersion"));
        for (var field : Set.of("FieldsToClarify", "OutOfScopeReason", "WarningMessage", "ProposedChanges")) {
            analysis.set(field, publicShape(field(output, field)));
        }
        var raw = field(output, "Raw");
        repository.saveAnalysis(request.id(), session.version(), new Analysis(analysisId, version, decision, analysis),
                raw.isMissingNode() ? analysis : raw, value(output, "PromptVersion"));
        data.put("LatestAnalysisID", analysisId.toString());
        var update = field(output, "Update");
        data.set("DraftBrief", TargetBriefJson.draft(field(data, "DraftBrief"), field(update, "DraftBrief"),
                field(output, "ProposedChanges"), now));
        for (var key : Set.of("MissingRequiredFields", "Assumptions", "Conflicts")) {
            data.set(key, field(update, key).isMissingNode() ? NODES.nullNode() : field(update, key));
        }
        int agentTurns = field(usage, "AgentTurns").asInt() + 1;
        usage.put("AgentTurns", agentTurns).put("LastActivityAt", now);
        data.set("Usage", usage);
        if ("out_of_scope".equals(decision)) {
            data.put("StopReason", "out_of_scope");
            finishUsage(data);
            save(session, data, "out_of_scope");
            return "out_of_scope";
        }
        if ("ready_for_confirmation".equals(decision)) {
            if (!array(update, "MissingRequiredFields").isEmpty()
                    || array(update, "Conflicts").valueStream().anyMatch(c -> !field(c, "Resolved").asBoolean())) {
                throw new IllegalArgumentException("analysis cannot confirm an unresolved brief");
            }
            data.put("StopReason", "brief_complete");
            save(session, data, "ready_for_confirmation");
            return "ready_for_confirmation";
        }
        var draft = field(output, "Questionnaire");
        var questions = array(draft, "Questions");
        var asked = array(data, "AskedQuestionIDs");
        var rounds = array(data, "Rounds");
        int required = (int) questions.valueStream().filter(q -> field(q, "Required").asBoolean()).count();
        int optional = questions.size() - required;
        if (!field(policy, "UnlimitedCollection").asBoolean()) {
            String reason = limitReached(policy, usage, questions.size(), required, optional);
            if (reason != null) {
                data.put("StopReason", reason);
                finishUsage(data);
                save(session, data, "exhausted");
                return "exhausted";
            }
        }
        var id = UUID.randomUUID().toString();
        var round = NODES.objectNode().put("ID", id).put("RequestID", request.id().toString())
                .put("SourceAnalysisID", analysisId.toString()).put("Sequence", rounds.size() + 1)
                .put("Version", field(draft, "Version").asInt()).put("Status", "awaiting_answer")
                .put("CreatedAt", now).put("PromptVersion", value(draft, "PromptVersion"))
                .put("RawOutput", value(draft, "RawOutput"));
        var seen = new HashSet<>(strings(asked));
        if (questions.isEmpty()) {
            throw new IllegalArgumentException("analysis did not provide a questionnaire");
        }
        for (var question : questions) {
            var questionId = value(question, "ID");
            if (questionId.isBlank() || !seen.add(questionId)) {
                throw new IllegalArgumentException("invalid or duplicate questionnaire question");
            }
            asked.add(questionId);
        }
        round.set("Questions", questions);
        rounds.add(round);
        data.set("Rounds", rounds);
        data.set("CurrentRound", round);
        data.set("AskedQuestionIDs", asked);
        usage.put("FormsGenerated", rounds.size()).put("QuestionsGenerated", asked.size())
                .put("RequiredGenerated", field(usage, "RequiredGenerated").asInt() + required)
                .put("OptionalGenerated", field(usage, "OptionalGenerated").asInt() + optional);
        save(session, data, "awaiting_answer");
        return "awaiting_answer";
    }

    public void fail(Session session) {
        var data = copy(session.payload());
        finishUsage(data);
        save(session, data, "failed");
    }

    public void reopen(Session session) {
        var data = copy(session.payload());
        var usage = copy(field(data, "Usage"));
        usage.remove("CompletedAt");
        data.set("Usage", usage);
        data.remove("StopReason");
        save(session, data, "collecting");
    }

    private String limitReached(JsonNode policy, JsonNode usage, int questions, int required, int optional) {
        if (field(usage, "AgentTurns").asInt() >= field(policy, "MaxAgentTurns").asInt()) {
            return "max_agent_turns_reached";
        }
        if (field(usage, "FormsGenerated").asInt() >= field(policy, "MaxForms").asInt()) {
            return "max_forms_reached";
        }
        if (questions > field(policy, "MaxQuestionsPerForm").asInt()
                || questions + field(usage, "QuestionsGenerated").asInt() > field(policy, "MaxQuestionsTotal").asInt()
                || required + field(usage, "RequiredGenerated").asInt() > field(policy, "MaxRequiredQuestionsTotal").asInt()
                || optional + field(usage, "OptionalGenerated").asInt() > field(policy, "MaxOptionalQuestionsTotal").asInt()) {
            return "max_questions_reached";
        }
        return null;
    }

    private void save(Session session, ObjectNode data, String status) {
        int version = session.version() + 1;
        data.put("Version", version).put("Status", status).put("UpdatedAt", Instant.now().toString());
        repository.saveSession(new Session(session.id(), session.requestId(), version, status, data));
    }

    private static void finishUsage(ObjectNode data) {
        var usage = copy(field(data, "Usage"));
        var now = Instant.now().toString();
        usage.put("CompletedAt", now).put("LastActivityAt", now);
        data.set("Usage", usage);
    }

    private static void requireVersion(Session session, int version) {
        if (session.version() != version) {
            throw ApiException.conflict("requirements_version_conflict", "requirements version has changed");
        }
    }

    private void requireUnexpired(Session session) {
        var policy = field(session.payload(), "Policy");
        var usage = field(session.payload(), "Usage");
        if (!field(policy, "UnlimitedCollection").asBoolean()
                && Instant.now().isAfter(Instant.parse(value(usage, "StartedAt"))
                        .plusNanos(field(policy, "MaxCollectionTime").asLong()))) {
            var data = copy(session.payload());
            var round = copy(field(data, "CurrentRound"));
            if ("awaiting_answer".equals(value(round, "Status"))) {
                var rounds = array(data, "Rounds");
                round.put("Status", "expired");
                rounds.set(rounds.size() - 1, round);
                data.set("Rounds", rounds);
                data.set("CurrentRound", round);
            }
            data.put("StopReason", "timeout");
            finishUsage(data);
            save(session, data, "exhausted");
            repository.transition(session.requestId(), "failed", "requirements", "requirements collection has expired");
            throw new Expired();
        }
    }

    private static boolean visible(JsonNode question, java.util.Map<String, Answer> answers) {
        var condition = field(question, "DependsOn");
        if (condition.isMissingNode() || condition.isNull()) {
            return true;
        }
        var previous = answers.get(value(condition, "QuestionID"));
        if (previous == null) {
            return false;
        }
        var allowed = strings(array(condition, "AllowedValues"));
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
        return switch (value(question, "Type")) {
            case "single_choice", "multi_choice" -> selected != null && !selected.isEmpty()
                    && selected.size() <= Math.max(1, field(question, "MaxAnswers").asInt())
                    && new HashSet<>(selected).size() == selected.size()
                    && selected.stream().allMatch(item -> array(question, "Options").valueStream()
                            .anyMatch(option -> value(option, "Value").equals(item)));
            case "free_text" -> answer.text() != null && !answer.text().isBlank()
                    && answer.text().strip().length() <= field(question, "MaxLength").asInt(2000);
            case "duration" -> answer.durationMinutes() != null && answer.durationMinutes() > 0;
            case "number" -> answer.number() != null;
            case "boolean" -> answer.booleanValue() != null;
            default -> false;
        };
    }

    private static ObjectNode answerNode(UUID round, Answer answer) {
        var data = NODES.objectNode().put("RoundID", round.toString()).put("QuestionID", answer.questionId());
        var values = data.putArray("SelectedValues");
        if (answer.selectedValues() != null) {
            answer.selectedValues().forEach(values::add);
        }
        data.put("Text", answer.text()).put("Number", answer.number()).put("DurationMinutes", answer.durationMinutes())
                .put("Boolean", answer.booleanValue());
        return data;
    }
}
