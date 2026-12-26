package com.courseai.api.generation;

import com.courseai.api.generation.model.GenerationModels;

import org.junit.jupiter.api.Test;
import tools.jackson.databind.DeserializationFeature;
import tools.jackson.databind.json.JsonMapper;

import static org.assertj.core.api.Assertions.assertThat;

class WorkerResultJsonTests {

    @Test
    void acceptsGoResultsThatOmitFailureMetadata() {
        var json = JsonMapper.builder().enable(DeserializationFeature.FAIL_ON_NULL_FOR_PRIMITIVES).build();
        var result = json.readerFor(GenerationModels.WorkerResult.class)
                .with(DeserializationFeature.FAIL_ON_TRAILING_TOKENS)
                .<GenerationModels.WorkerResult>readValue("""
                        {"version":2,"jobId":"14da2186-8c14-4bda-9879-25b8c95043b5",
                         "requestId":"0754de32-12c6-40cd-897c-3a1c6de2b214","kind":"brief_questionnaire",
                         "dispatchSeq":1,"status":"success","output":{"decision":"ask_questions"}}
                        """);
        assertThat(result.status()).isEqualTo(GenerationModels.ResultStatus.success);
        assertThat(result.retryable()).isNull();
        assertThat(result.errorCode()).isNull();
    }
}
