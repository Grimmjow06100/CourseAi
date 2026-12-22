package com.courseai.api.generation;

import static org.assertj.core.api.Assertions.assertThat;

import com.courseai.api.generation.model.TargetBriefJson;
import org.junit.jupiter.api.Test;
import tools.jackson.databind.json.JsonMapper;

class TargetBriefJsonTests {

    private final JsonMapper json = JsonMapper.builder().build();

    @Test
    void normalizesALegacyPascalCaseBrief() {
        var brief = TargetBriefJson.normalize(json.readTree("""
                {"Title":"Linux","Scope":{"IncludedTopics":["ls"]},
                 "Assessment":{"Certification":{"Name":"LPIC","ReferenceURL":"https://example.org"}}}
                """));
        assertThat(brief.path("title").asString()).isEqualTo("Linux");
        assertThat(brief.path("scope").path("includedTopics").get(0).asString()).isEqualTo("ls");
        var certification = brief.path("assessment").path("certification");
        assertThat(certification.path("referenceUrl").asString()).isEqualTo("https://example.org");
        assertThat(certification.has("referenceURL")).isFalse();
        assertThat(brief.path("resolution").isObject()).isTrue();
    }

    @Test
    void theServerOwnsDraftVersionConfirmationAndEvidence() {
        var first = TargetBriefJson.draft(json.readTree("{}"), json.readTree("""
                {"title":"Linux","version":7,"confirmedAt":"2026-01-01T00:00:00Z",
                 "resolution":{"confirmedByUser":true,"assumptions":[{"field":"title"}]}}
                """), json.readTree("""
                [{"FieldPath":"title","Source":"explicit","Confidence":"high","Status":"known"},
                 {"FieldPath":"subject","Source":"inferred","Confidence":"low","Status":"known"}]
                """), "2026-12-19T10:00:00Z");
        assertThat(first.path("version").asInt()).isEqualTo(1);
        assertThat(first.path("confirmedAt").isNull()).isTrue();
        assertThat(first.path("resolution").path("confirmedByUser").asBoolean()).isFalse();
        assertThat(first.path("resolution").path("assumptions").size()).isZero();
        assertThat(first.path("resolution").path("evidence").size()).isEqualTo(2);

        var second = TargetBriefJson.draft(first, json.readTree("{\"title\":\"Linux\"}"), json.readTree("""
                [{"FieldPath":"subject","Source":"inferred","Confidence":"low","Status":"ambiguous"}]
                """), "2026-12-19T11:00:00Z");
        assertThat(second.path("version").asInt()).isEqualTo(2);
        var evidence = second.path("resolution").path("evidence");
        assertThat(evidence.size()).isEqualTo(1);
        assertThat(evidence.get(0).path("fieldPath").asString()).isEqualTo("title");
        assertThat(evidence.get(0).path("updatedAt").asString()).isEqualTo("2026-12-19T10:00:00Z");

        var confirmed = TargetBriefJson.confirmed(second, json.readTree("""
                [{"Field":"title","Value":"Linux","Reason":"prompt","AcceptedByUser":false}]
                """), json.readTree("[]"), "2026-12-19T12:00:00Z");
        assertThat(confirmed.path("version").asInt()).isEqualTo(2);
        assertThat(confirmed.path("confirmedAt").asString()).isEqualTo("2026-12-19T12:00:00Z");
        assertThat(confirmed.path("resolution").path("confirmedByUser").asBoolean()).isTrue();
        assertThat(confirmed.path("resolution").path("assumptions").get(0).path("field").asString()).isEqualTo("title");
        assertThat(confirmed.path("resolution").path("evidence").get(0).path("confirmed").asBoolean()).isTrue();
    }
}
