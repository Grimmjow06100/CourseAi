package com.courseai.api.common.jdbc;

import java.sql.ResultSet;
import java.sql.SQLException;
import java.time.Instant;
import java.time.OffsetDateTime;
import java.util.UUID;

import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

/** Column readers shared by the JDBC repositories. Every timestamp column is a {@code timestamptz}. */
public final class Rows {

    private Rows() {}

    public static UUID uuid(ResultSet row, String column) throws SQLException {
        return row.getObject(column, UUID.class);
    }

    public static Instant instant(ResultSet row, String column) throws SQLException {
        var value = row.getObject(column, OffsetDateTime.class);
        return value == null ? null : value.toInstant();
    }

    /** Reads a JSON column; SQL {@code null} stays {@code null}. */
    public static JsonNode json(JsonMapper mapper, ResultSet row, String column) throws SQLException {
        var value = row.getString(column);
        return value == null ? null : mapper.readTree(value);
    }

    /** Joins column names for a select list, each prefixed with the table alias when one is given. */
    public static String columns(String alias, String... names) {
        var prefix = alias == null ? "" : alias + ".";
        return java.util.Arrays.stream(names).map(name -> prefix + name)
                .collect(java.util.stream.Collectors.joining(", "));
    }

    /** Escapes LIKE wildcards so that user input matches literally with {@code escape '!'}. */
    public static String containsPattern(String text) {
        var escaped = text.replace("!", "!!").replace("%", "!%").replace("_", "!_");
        return "%" + escaped + "%";
    }
}
