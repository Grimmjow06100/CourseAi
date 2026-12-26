package com.courseai.api;

import com.courseai.api.catalog.model.CatalogModels;
import com.courseai.api.generation.model.GenerationModels;
import com.courseai.api.generation.service.GenerationQueryService;
import com.courseai.api.quiz.model.QuizModels;

import java.io.IOException;
import java.util.Arrays;
import java.util.List;
import java.util.Map;

import com.fasterxml.jackson.annotation.JsonProperty;
import org.junit.jupiter.api.Test;
import org.springframework.core.io.ClassPathResource;
import tools.jackson.databind.json.JsonMapper;

import static org.assertj.core.api.Assertions.assertThat;

/** The records the API reads and writes have exactly the properties of their OpenAPI schema. */
class ResponseContractTests {

    private static final Map<String, Class<? extends Record>> SCHEMAS = Map.ofEntries(
            Map.entry("SubmitRequirementsAnswersRequest", GenerationModels.Answers.class),
            Map.entry("QuestionnaireAnswerRequest", GenerationModels.Answer.class),
            Map.entry("ConfirmRequirementsRequest", GenerationModels.Confirmation.class),
            Map.entry("BriefOverrideRequest", GenerationModels.BriefOverride.class),
            Map.entry("GenerationStatusResponse", GenerationQueryService.Status.class),
            Map.entry("GenerationSummaryResponse", GenerationQueryService.Summary.class),
            Map.entry("GenerationRequestResponse", GenerationQueryService.RequestView.class),
            Map.entry("GenerationAnalysisResponse", GenerationQueryService.AnalysisView.class),
            Map.entry("RequirementsCollectionResponse", GenerationQueryService.RequirementsView.class),
            Map.entry("QuestionnaireResponse", GenerationQueryService.Questionnaire.class),
            Map.entry("GenerationActionRequiredResponse", GenerationQueryService.Action.class),
            Map.entry("CourseSummaryResponse", CatalogModels.Summary.class),
            Map.entry("CourseResponse", CatalogModels.CourseDetail.class),
            Map.entry("ModuleResponse", CatalogModels.ModuleDetail.class),
            Map.entry("LessonResponse", CatalogModels.LessonDetail.class),
            Map.entry("QuizStateResponse", CatalogModels.QuizState.class),
            Map.entry("QuizResponse", QuizModels.QuizView.class),
            Map.entry("QuizQuestionResponse", QuizModels.QuestionView.class),
            Map.entry("QuizOptionResponse", QuizModels.Option.class),
            Map.entry("SubmitQuizAttemptRequest", QuizModels.Submission.class),
            Map.entry("QuizAnswerRequest", QuizModels.Answer.class),
            Map.entry("QuizAttemptResponse", QuizModels.AttemptResult.class),
            Map.entry("QuizQuestionResultResponse", QuizModels.QuestionResult.class),
            Map.entry("LessonReferenceResponse", QuizModels.LessonRef.class));

    @Test
    void recordsMatchTheirSchema() throws IOException {
        try (var contract = new ClassPathResource("static/openapi.json").getInputStream()) {
            var schemas = JsonMapper.shared().readTree(contract).path("components").path("schemas");
            assertThat(SCHEMAS).allSatisfy((name, type) ->
                    assertThat(names(type)).as(name)
                            .containsExactlyInAnyOrderElementsOf(schemas.path(name).path("properties").propertyNames()));
        }
    }

    private static List<String> names(Class<? extends Record> type) {
        return Arrays.stream(type.getRecordComponents()).map(component -> {
            var renamed = component.getAccessor().getAnnotation(JsonProperty.class);
            return renamed == null || renamed.value().isEmpty() ? component.getName() : renamed.value();
        }).toList();
    }
}