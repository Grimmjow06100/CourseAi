package com.courseai.api.generation.service;

import com.courseai.api.generation.model.GenerationModels.JobStatus;
import org.junit.jupiter.api.Test;

import static org.assertj.core.api.Assertions.assertThat;

class GenerationTrackingServiceTests {

    @Test
    void everyJobStatusHasAPriority() {
        assertThat(GenerationTrackingService.PRIORITY).containsExactlyInAnyOrder(JobStatus.values());
    }
}
