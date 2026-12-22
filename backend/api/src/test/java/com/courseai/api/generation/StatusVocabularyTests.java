package com.courseai.api.generation;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Arrays;
import java.util.List;
import java.util.regex.Pattern;

import com.courseai.api.catalog.model.CatalogModels.CourseStatus;
import org.junit.jupiter.api.Test;
import org.springframework.core.io.ClassPathResource;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

import static com.courseai.api.generation.model.GenerationModels.*;
import static org.assertj.core.api.Assertions.assertThat;

/**
 * The same names are declared by the API, the OpenAPI contract and the worker. The database side is checked in
 * GenerationFlowTests. The worker sources are read from the sibling directory, so this needs the full repository.
 */
class StatusVocabularyTests {

    private static final Path WORKER = Path.of("..", "workers", "internal");

    @Test
    void enumsMatchTheOpenApiContract() throws IOException {
        JsonNode schemas;
        try (var contract = new ClassPathResource("static/openapi.json").getInputStream()) {
            schemas = JsonMapper.shared().readTree(contract).path("components").path("schemas");
        }
        assertThat(values(schemas.path("JobKind"))).containsExactlyInAnyOrderElementsOf(names(Kind.values()));
        assertThat(values(schemas.path("JobStatus"))).containsExactlyInAnyOrderElementsOf(names(JobStatus.values()));
        assertThat(values(schemas.path("PipelineStatus")))
                .containsExactlyInAnyOrderElementsOf(names(PipelineStatus.values()));
        assertThat(values(schemas.path("CourseStatus"))).containsExactlyInAnyOrderElementsOf(names(CourseStatus.values()));

        var requirements = schemas.valueStream().map(schema -> schema.path("properties").path("requirementsStatus"))
                .filter(JsonNode::isObject).toList();
        assertThat(requirements).isNotEmpty().allSatisfy(property -> assertThat(values(property))
                .containsExactlyInAnyOrderElementsOf(names(RequirementsStatus.values())));
        var sessions = schemas.valueStream().map(schema -> schema.path("properties").path("status"))
                .filter(property -> values(property).contains("awaiting_answer")).toList();
        assertThat(sessions).isNotEmpty().allSatisfy(property -> assertThat(values(property))
                .containsExactlyInAnyOrderElementsOf(names(RequirementsStatus.values())));
    }

    @Test
    void enumsMatchTheWorker() throws IOException {
        assertThat(goConstants("domain/generation_jobs.go", "GenerationJobKind"))
                .containsExactlyInAnyOrderElementsOf(names(Kind.values()));
        assertThat(goConstants("domain/generation_jobs.go", "GenerationJobStatus"))
                .containsExactlyInAnyOrderElementsOf(names(JobStatus.values()));
        assertThat(goConstants("domain/statuses.go", "GenerationPipelineStatus"))
                .containsExactlyInAnyOrderElementsOf(names(PipelineStatus.values()));
        assertThat(goConstants("domain/statuses.go", "CourseGenerationStatus"))
                .containsExactlyInAnyOrderElementsOf(names(CourseStatus.values()));
        // The worker only reads sessions: it must know every value the API sends, and may know more.
        assertThat(goConstants("domain/requirements_state.go", "RequirementsSessionStatus"))
                .containsAll(names(RequirementsStatus.values()));
        // The worker writes result statuses as literals.
        var results = Pattern.compile("Status(?:: |, result\\.Output, result\\.ErrorCode(?:, result\\.Retryable)? = )\"(\\w+)\"")
                .matcher(Files.readString(WORKER.resolve("infrastructure/sqs/result_worker.go")));
        assertThat(results.results().map(match -> match.group(1)).distinct().toList())
                .containsExactlyInAnyOrderElementsOf(names(ResultStatus.values()));
    }

    private static List<String> goConstants(String file, String type) throws IOException {
        var constants = Pattern.compile("(?m)^\\s*\\w+\\s+" + type + "\\s*=\\s*\"([^\"]*)\"")
                .matcher(Files.readString(WORKER.resolve(file)));
        return constants.results().map(match -> match.group(1)).toList();
    }

    private static List<String> values(JsonNode schema) {
        return schema.path("enum").valueStream().map(JsonNode::asString).toList();
    }

    private static List<String> names(Enum<?>[] values) {
        return Arrays.stream(values).map(Enum::name).toList();
    }
}
