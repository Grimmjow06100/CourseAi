package com.courseai.api.generation;

import com.courseai.api.common.http.ApiException;
import com.courseai.api.generation.model.BriefOverrides;
import com.courseai.api.generation.model.GenerationModels.BriefOverride;
import com.courseai.api.generation.model.TargetBriefJson;

import java.util.List;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;
import tools.jackson.databind.json.JsonMapper;
import tools.jackson.databind.node.ObjectNode;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

class BriefOverridesTests {

    private static final String NOW = "2026-12-26T12:00:00Z";
    private final JsonMapper json = JsonMapper.builder().build();

    @Test
    void closedFieldsAreReplacedAndAttributedToTheLearner() {
        var brief = brief();
        BriefOverrides.apply(brief, List.of(override("targetLevel", "\"advanced\""), override("scope.depth", "\"professional\""),
                override("scope.requiredTechnologies", "[{\"name\":\" Bash \",\"version\":\"5\"}]")), NOW);

        assertThat(brief.path("targetLevel").asString()).isEqualTo("advanced");
        assertThat(brief.path("scope").path("depth").asString()).isEqualTo("professional");
        var technology = brief.path("scope").path("requiredTechnologies").get(0);
        assertThat(technology.path("name").asString()).isEqualTo("Bash");
        assertThat(technology.path("version").asString()).isEqualTo("5");
        assertThat(technology.path("usage").isNull()).isTrue();
        var evidence = brief.path("resolution").path("evidence");
        assertThat(evidence.valueStream().map(entry -> entry.path("fieldPath").asString() + ":" + entry.path("source").asString()))
                .containsExactly("title:explicit", "scope.depth:user_edit", "scope.requiredTechnologies:user_edit",
                        "targetLevel:user_edit");
    }

    @ParameterizedTest
    @CsvSource(delimiter = '|', quoteCharacter = '`', value = {
            "title | \"Autre titre\"",
            "goals | [\"Autre\"]",
            "language | \"de\"",
            "targetLevel | \"unknown\"",
            "targetLevel | null",
            "targetLevel | \"beginner\"",
            "scope.requiredTechnologies | [{\"name\":\" \"}]",
            "scope.requiredTechnologies | [{\"name\":\"Zsh\"}]",
            "scope.requiredTechnologies | [{\"name\":\"Bash\"},{\"name\":\"bash\"}]",
            "scope.forbiddenTechnologies | \"Zsh\""})
    void otherCorrectionsAreRefused(String path, String value) {
        assertThatThrownBy(() -> BriefOverrides.apply(brief(), List.of(override(path, value)), NOW))
                .isInstanceOf(ApiException.class);
    }

    @Test
    void aFieldIsCorrectedOnce() {
        assertThatThrownBy(() -> BriefOverrides.apply(brief(),
                List.of(override("language", "\"fr\""), override("language", "\"en\"")), NOW)).isInstanceOf(ApiException.class);
    }

    private BriefOverride override(String path, String value) {
        return new BriefOverride(path, json.readTree(value));
    }

    private ObjectNode brief() {
        return TargetBriefJson.normalize(json.readTree("""
                {"title":"Linux","language":"fr","currentLevel":"intermediate","targetLevel":"advanced",
                 "scope":{"depth":"practical","requiredTechnologies":[],"forbiddenTechnologies":["Zsh"]},
                 "resolution":{"evidence":[{"fieldPath":"title","source":"explicit"},
                   {"fieldPath":"targetLevel","source":"inferred"}]}}
                """));
    }
}
