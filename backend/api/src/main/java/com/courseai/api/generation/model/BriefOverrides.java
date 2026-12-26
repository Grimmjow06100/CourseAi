package com.courseai.api.generation.model;

import static com.courseai.api.generation.model.GenerationJson.NODES;
import static com.courseai.api.generation.model.GenerationJson.array;
import static com.courseai.api.generation.model.GenerationJson.field;
import static com.courseai.api.generation.model.GenerationJson.value;

import java.util.HashSet;
import java.util.List;
import java.util.Locale;
import java.util.Set;

import com.courseai.api.common.http.ApiException;
import com.courseai.api.generation.model.GenerationModels.BriefOverride;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.node.ArrayNode;
import tools.jackson.databind.node.ObjectNode;

/** Corrections a learner may make while confirming the brief. The fields written by the model stay read-only. */
public final class BriefOverrides {

    private static final List<String> LEVELS = List.of("beginner", "intermediate", "advanced", "expert");
    private static final Set<String> LANGUAGES = Set.of("fr", "en");
    private static final Set<String> DEPTHS = Set.of("overview", "practical", "professional", "advanced");
    private static final int MAX_TECHNOLOGIES = 20;
    private static final int MAX_TEXT = 100;

    private BriefOverrides() {}

    /** Applies the corrections to the draft in place and records the learner as their origin. */
    public static void apply(ObjectNode brief, List<BriefOverride> overrides, String now) {
        if (overrides == null || overrides.isEmpty()) {
            return;
        }
        var paths = new HashSet<String>();
        for (var override : overrides) {
            if (!paths.add(override.fieldPath())) {
                throw ApiException.badRequest("duplicate brief correction");
            }
            var value = override.value();
            switch (override.fieldPath()) {
                case "currentLevel", "targetLevel" -> brief.set(override.fieldPath(), choice(value, LEVELS));
                case "language" -> brief.set("language", choice(value, LANGUAGES));
                case "scope.depth" -> scope(brief).set("depth", choice(value, DEPTHS));
                case "scope.requiredTechnologies" -> scope(brief).set("requiredTechnologies", required(value));
                case "scope.forbiddenTechnologies" -> scope(brief).set("forbiddenTechnologies", forbidden(value));
                default -> throw ApiException.badRequest("this brief field cannot be corrected");
            }
        }
        requireOrderedLevels(value(brief, "currentLevel"), value(brief, "targetLevel"));
        requireDistinctTechnologies(scope(brief));
        var resolution = (ObjectNode) brief.get("resolution");
        var evidence = NODES.arrayNode();
        array(resolution, "evidence").valueStream().filter(entry -> !paths.contains(value(entry, "fieldPath")))
                .forEach(evidence::add);
        paths.stream().sorted().forEach(path -> evidence.add(NODES.objectNode().put("fieldPath", path)
                .put("source", "user_edit").put("confidence", "high").put("confirmed", true).put("updatedAt", now)));
        resolution.set("evidence", evidence);
    }

    /** Refuses a target below the current level. A missing or unknown level is not compared. */
    public static void requireOrderedLevels(String current, String target) {
        if (current != null && target != null && LEVELS.contains(current) && LEVELS.contains(target)
                && LEVELS.indexOf(target) < LEVELS.indexOf(current)) {
            throw ApiException.badRequest("target level is below the current level");
        }
    }

    private static ObjectNode scope(ObjectNode brief) {
        return brief.get("scope") instanceof ObjectNode scope ? scope : brief.putObject("scope");
    }

    private static JsonNode choice(JsonNode value, java.util.Collection<String> accepted) {
        if (!value.isString() || !accepted.contains(value.asString())) {
            throw ApiException.badRequest("invalid brief correction");
        }
        return value;
    }

    private static ArrayNode required(JsonNode value) {
        var result = NODES.arrayNode();
        for (var item : items(value)) {
            var technology = NODES.objectNode().put("name", text(field(item, "name")));
            for (var optional : List.of("version", "usage")) {
                var detail = field(item, optional);
                if (detail.isMissingNode() || detail.isNull()) {
                    technology.putNull(optional);
                } else {
                    technology.put(optional, text(detail));
                }
            }
            result.add(technology);
        }
        return result;
    }

    private static ArrayNode forbidden(JsonNode value) {
        var result = NODES.arrayNode();
        items(value).forEach(item -> result.add(text(item)));
        return result;
    }

    private static ArrayNode items(JsonNode value) {
        if (!(value instanceof ArrayNode items) || items.size() > MAX_TECHNOLOGIES) {
            throw ApiException.badRequest("invalid brief correction");
        }
        return items;
    }

    private static String text(JsonNode value) {
        if (!value.isString() || value.asString().isBlank() || value.asString().strip().length() > MAX_TEXT) {
            throw ApiException.badRequest("invalid brief correction");
        }
        return value.asString().strip();
    }

    private static void requireDistinctTechnologies(ObjectNode scope) {
        var names = new HashSet<String>();
        array(scope, "requiredTechnologies").forEach(item -> addDistinct(names, value(item, "name")));
        array(scope, "forbiddenTechnologies").forEach(item -> addDistinct(names, item.asString()));
    }

    private static void addDistinct(Set<String> names, String name) {
        if (!names.add(name.toLowerCase(Locale.ROOT))) {
            throw ApiException.badRequest("a technology is repeated, or both required and forbidden");
        }
    }
}
