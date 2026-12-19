package com.courseai.api.generation.model;

import static com.courseai.api.generation.model.GenerationJson.NODES;
import static com.courseai.api.generation.model.GenerationJson.array;
import static com.courseai.api.generation.model.GenerationJson.copy;
import static com.courseai.api.generation.model.GenerationJson.field;
import static com.courseai.api.generation.model.GenerationJson.publicShape;
import static com.courseai.api.generation.model.GenerationJson.value;

import java.util.LinkedHashMap;

import tools.jackson.databind.JsonNode;
import tools.jackson.databind.node.ArrayNode;
import tools.jackson.databind.node.ObjectNode;

/**
 * Pure transformations of the target brief document. The brief uses the
 * lowerCamelCase names of the OpenAPI {@code TargetBriefResponse} everywhere:
 * in PostgreSQL, in worker commands and in HTTP responses. The server owns
 * {@code version}, {@code confirmedAt} and {@code resolution}; the model only
 * proposes the other fields.
 */
public final class TargetBriefJson {

    private TargetBriefJson() {}

    /** Converts a brief, including a legacy PascalCase one, to its canonical names. */
    public static ObjectNode normalize(JsonNode source) {
        var brief = copy(publicShape(source));
        var certification = field(field(brief, "assessment"), "certification");
        if (certification instanceof ObjectNode legacy && legacy.has("referenceURL")) {
            legacy.set("referenceUrl", legacy.get("referenceURL"));
            legacy.remove("referenceURL");
        }
        if (!(brief.get("resolution") instanceof ObjectNode)) {
            brief.putObject("resolution");
        }
        return brief;
    }

    /**
     * Builds the next draft from the model projection. The draft version follows
     * the previous draft and evidence records which analysis observed each field.
     */
    public static ObjectNode draft(JsonNode previous, JsonNode proposed, JsonNode proposals, String now) {
        var before = normalize(previous);
        var brief = normalize(proposed);
        brief.put("version", Math.max(0, field(before, "version").asInt(0)) + 1);
        brief.putNull("confirmedAt");
        var resolution = (ObjectNode) brief.get("resolution");
        resolution.put("confirmedByUser", false);
        if (!resolution.path("needsDiagnostic").isBoolean()) {
            resolution.put("needsDiagnostic", false);
        }
        resolution.putArray("assumptions");
        resolution.putArray("conflicts");
        resolution.set("evidence", evidence(field(field(before, "resolution"), "evidence"), proposals, now));
        return brief;
    }

    /** Freezes the draft the user confirmed, with the assumptions and conflicts shown to them. */
    public static ObjectNode confirmed(JsonNode draft, JsonNode assumptions, JsonNode conflicts, String now) {
        var brief = normalize(draft);
        brief.put("version", Math.max(1, field(brief, "version").asInt(0)));
        brief.put("confirmedAt", now);
        var resolution = (ObjectNode) brief.get("resolution");
        resolution.put("confirmedByUser", true);
        if (!resolution.path("needsDiagnostic").isBoolean()) {
            resolution.put("needsDiagnostic", false);
        }
        resolution.set("assumptions", items(assumptions));
        resolution.set("conflicts", items(conflicts));
        var evidence = NODES.arrayNode();
        for (var entry : array(resolution, "evidence")) {
            evidence.add(copy(entry).put("confirmed", true));
        }
        resolution.set("evidence", evidence);
        return brief;
    }

    private static ArrayNode evidence(JsonNode previous, JsonNode proposals, String now) {
        var byField = new LinkedHashMap<String, JsonNode>();
        if (previous instanceof ArrayNode entries) {
            entries.forEach(entry -> byField.put(value(entry, "fieldPath"), entry));
        }
        if (proposals instanceof ArrayNode changes) {
            for (var change : changes) {
                String path = value(change, "FieldPath");
                if (path.isBlank()) {
                    continue;
                }
                if (!"known".equals(value(change, "Status"))) {
                    byField.remove(path);
                    continue;
                }
                byField.put(path, NODES.objectNode().put("fieldPath", path).put("source", value(change, "Source"))
                        .put("confidence", value(change, "Confidence")).put("confirmed", false).put("updatedAt", now));
            }
        }
        var result = NODES.arrayNode();
        byField.values().forEach(result::add);
        return result;
    }

    private static ArrayNode items(JsonNode source) {
        var shaped = publicShape(source);
        return shaped instanceof ArrayNode elements ? elements : NODES.arrayNode();
    }
}
