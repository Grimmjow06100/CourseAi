package com.courseai.api.generation.repository;

import com.courseai.api.generation.model.GenerationJson;
import com.courseai.api.generation.service.GenerationTrackingService;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.time.OffsetDateTime;
import java.util.List;
import java.util.UUID;

import com.courseai.api.common.http.ApiException;
import org.springframework.core.io.ClassPathResource;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Repository;
import tools.jackson.databind.json.JsonMapper;
import tools.jackson.databind.node.ObjectNode;

@Repository
public class GenerationTrackingRepository {

    private final JdbcClient jdbc;
    private final JsonMapper json;
    private final String snapshotQuery;

    GenerationTrackingRepository(JdbcClient jdbc, JsonMapper json) throws IOException {
        this.jdbc = jdbc;
        this.json = json;
        this.snapshotQuery = new ClassPathResource("sql/generation-tracking.sql").getContentAsString(StandardCharsets.UTF_8);
    }

    public ObjectNode snapshot(String owner, UUID id) {
        var source = jdbc.sql(snapshotQuery).param("request", id).param("owner", owner).query(String.class).optional()
                .orElseThrow(() -> ApiException.notFound("generation request"));
        return GenerationJson.copy(json.readTree(source));
    }

    public List<GenerationTrackingService.Event> events(UUID request, long cursor, int limit) {
        return jdbc.sql("""
                select id, generation_attempt, job_id, kind, status, target_id, operation_version, attempt_count, occurred_at
                from generation_events where request_id = :request and (:cursor = 0 or id < :cursor)
                order by id desc limit :limit
                """).param("request", request).param("cursor", cursor).param("limit", limit).query((r, n) ->
                        new GenerationTrackingService.Event(Long.toString(r.getLong("id")), r.getInt("generation_attempt"),
                                r.getObject("job_id", UUID.class), r.getString("kind"), r.getString("status"),
                                r.getObject("target_id", UUID.class), r.getObject("operation_version", Integer.class),
                                r.getObject("attempt_count", Integer.class), r.getObject("occurred_at", OffsetDateTime.class)
                                .toInstant())).list();
    }
}
