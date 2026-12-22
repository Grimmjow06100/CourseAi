package com.courseai.api.generation.model;

import java.util.ArrayList;
import java.util.List;

import tools.jackson.databind.JsonNode;
import tools.jackson.databind.node.ArrayNode;
import tools.jackson.databind.node.JsonNodeFactory;
import tools.jackson.databind.node.ObjectNode;

/**
 * Readers for the JSON documents exchanged with the worker and stored in PostgreSQL. Every document uses the
 * lowerCamelCase names of the OpenAPI contract: a name is read as written, without conversion.
 */
public final class GenerationJson {

    public static final JsonNodeFactory NODES = JsonNodeFactory.instance;

    private GenerationJson() {}

    public static JsonNode field(JsonNode object, String name) {
        if (object == null) {
            return NODES.missingNode();
        }
        return object.path(name);
    }

    public static String value(JsonNode node, String name) {
        return field(node, name).asString("");
    }

    public static ArrayNode array(JsonNode node, String name) {
        var value = field(node, name);
        return value instanceof ArrayNode elements ? elements : NODES.arrayNode();
    }

    public static List<String> strings(JsonNode node) {
        var values = new ArrayList<String>();
        node.forEach(value -> values.add(value.asString()));
        return values;
    }

    public static ObjectNode copy(JsonNode node) {
        return node instanceof ObjectNode object ? object.deepCopy() : NODES.objectNode();
    }

    /** Replaces an absent field with an explicit JSON null, ready to be stored in another document. */
    public static JsonNode orNull(JsonNode value) {
        return value == null || value.isMissingNode() ? NODES.nullNode() : value;
    }
}
