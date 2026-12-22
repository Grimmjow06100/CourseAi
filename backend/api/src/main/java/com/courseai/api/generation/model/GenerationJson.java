package com.courseai.api.generation.model;

import java.util.ArrayList;
import java.util.List;

import tools.jackson.databind.JsonNode;
import tools.jackson.databind.node.ArrayNode;
import tools.jackson.databind.node.JsonNodeFactory;
import tools.jackson.databind.node.ObjectNode;

public final class GenerationJson {

    public static final JsonNodeFactory NODES = JsonNodeFactory.instance;

    private GenerationJson() {}

    public static JsonNode field(JsonNode object, String name) {
        if (object == null) {
            return NODES.missingNode();
        }
        if (object.has(name)) {
            return object.path(name);
        }
        return object.path(publicKey(name));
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

    public static JsonNode publicShape(JsonNode value) {
        if (value == null || value.isMissingNode()) {
            return NODES.nullNode();
        }
        if (value instanceof ObjectNode object) {
            var converted = NODES.objectNode();
            object.properties().forEach(entry -> converted.set(publicKey(entry.getKey()), publicShape(entry.getValue())));
            return converted;
        }
        if (value instanceof ArrayNode array) {
            var converted = NODES.arrayNode();
            array.forEach(element -> converted.add(publicShape(element)));
            return converted;
        }
        return value;
    }

    private static String publicKey(String name) {
        if ("ID".equals(name)) {
            return "id";
        }
        String lower = Character.toLowerCase(name.charAt(0)) + name.substring(1);
        return lower.endsWith("ID") ? lower.substring(0, lower.length() - 2) + "Id" : lower;
    }
}
