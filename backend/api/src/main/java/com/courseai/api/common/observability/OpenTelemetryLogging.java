package com.courseai.api.common.observability;

import io.opentelemetry.api.OpenTelemetry;
import io.opentelemetry.instrumentation.logback.appender.v1_0.OpenTelemetryAppender;
import org.springframework.beans.factory.InitializingBean;
import org.springframework.stereotype.Component;

/** Connects the Logback OTEL appender to the SDK so log records reach the OTLP exporter. */
@Component
class OpenTelemetryLogging implements InitializingBean {

    private final OpenTelemetry openTelemetry;

    OpenTelemetryLogging(OpenTelemetry openTelemetry) {
        this.openTelemetry = openTelemetry;
    }

    @Override
    public void afterPropertiesSet() {
        OpenTelemetryAppender.install(openTelemetry);
    }
}
