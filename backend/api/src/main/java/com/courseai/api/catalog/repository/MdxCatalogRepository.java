package com.courseai.api.catalog.repository;

import java.util.Optional;

import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Repository;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

/** Versions of the components a lesson may use. The database refuses to change a published version. */
@Repository
public class MdxCatalogRepository {

    private final JdbcClient jdbc;
    private final JsonMapper json;

    MdxCatalogRepository(JdbcClient jdbc, JsonMapper json) {
        this.jdbc = jdbc;
        this.json = json;
    }

    /** A retired version stays readable for the lessons written with it; a draft is not public. */
    public Optional<JsonNode> published(int version) {
        return jdbc.sql("select catalog from mdx_catalog_versions where version = :version and status <> 'draft'")
                .param("version", version).query(String.class).optional().map(json::readTree);
    }
}
