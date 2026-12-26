package com.courseai.api.generation;

import static org.assertj.core.api.Assertions.assertThat;

import com.courseai.api.generation.model.TargetBriefJson;
import org.junit.jupiter.api.Test;
import tools.jackson.databind.json.JsonMapper;

class TargetBriefJsonTests {

    private final JsonMapper json = JsonMapper.builder().build();

    @Test
    void normalizingKeepsTheBriefAndGuaranteesItsResolution() {
        var source = json.readTree("""
                {"title":"Linux","scope":{"includedTopics":["ls"]}}
                """);
        var brief = TargetBriefJson.normalize(source);
        assertThat(brief.path("title").asString()).isEqualTo("Linux");
        assertThat(brief.path("scope")).isEqualTo(source.path("scope"));
        assertThat(brief.path("resolution").isObject()).isTrue();
        assertThat(source.has("resolution")).isFalse();
    }

    @Test
    void theServerOwnsDraftVersionConfirmationAndEvidence() {
        var first = TargetBriefJson.draft(json.readTree("{}"), json.readTree("""
                {"title":"Linux","version":7,"confirmedAt":"2026-01-01T00:00:00Z",
                 "resolution":{"confirmedByUser":true,"assumptions":[{"field":"title"}]}}
                """), json.readTree("""
                [{"fieldPath":"title","source":"explicit","confidence":"high"},
                 {"fieldPath":"subject","source":"inferred","confidence":"low"}]
                """), "2026-12-19T10:00:00Z");
        assertThat(first.path("version").asInt()).isEqualTo(1);
        assertThat(first.path("confirmedAt").isNull()).isTrue();
        assertThat(first.path("resolution").path("confirmedByUser").asBoolean()).isFalse();
        assertThat(first.path("resolution").path("assumptions").size()).isZero();
        assertThat(first.path("resolution").path("evidence").size()).isEqualTo(2);

        var second = TargetBriefJson.draft(first, json.readTree("{\"title\":\"Linux\"}"), json.readTree("""
                [{"fieldPath":"subject","source":"clarification","confidence":"high"}]
                """), "2026-12-19T11:00:00Z");
        assertThat(second.path("version").asInt()).isEqualTo(2);
        var evidence = second.path("resolution").path("evidence");
        assertThat(evidence.size()).isEqualTo(2);
        assertThat(evidence.get(0).path("fieldPath").asString()).isEqualTo("title");
        assertThat(evidence.get(0).path("updatedAt").asString()).isEqualTo("2026-12-19T10:00:00Z");
        assertThat(evidence.get(1).path("source").asString()).isEqualTo("clarification");
        assertThat(evidence.get(1).path("updatedAt").asString()).isEqualTo("2026-12-19T11:00:00Z");

        var confirmed = TargetBriefJson.confirmed(second, json.readTree("""
                [{"field":"title","value":"Linux","reason":"prompt","acceptedByUser":false}]
                """), json.readTree("[]"), "2026-12-19T12:00:00Z");
        assertThat(confirmed.path("version").asInt()).isEqualTo(2);
        assertThat(confirmed.path("confirmedAt").asString()).isEqualTo("2026-12-19T12:00:00Z");
        assertThat(confirmed.path("resolution").path("confirmedByUser").asBoolean()).isTrue();
        assertThat(confirmed.path("resolution").path("assumptions").get(0).path("field").asString()).isEqualTo("title");
        assertThat(confirmed.path("resolution").path("evidence").get(0).path("confirmed").asBoolean()).isTrue();
    }
}
