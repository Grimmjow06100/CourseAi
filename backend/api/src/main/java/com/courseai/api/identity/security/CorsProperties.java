package com.courseai.api.identity.security;

import java.net.URI;
import java.util.List;

import jakarta.validation.constraints.AssertTrue;
import jakarta.validation.constraints.NotEmpty;
import org.springframework.boot.context.properties.ConfigurationProperties;
import org.springframework.validation.annotation.Validated;

@Validated
@ConfigurationProperties("app.cors")
public record CorsProperties(@NotEmpty List<URI> allowedOrigins) {

    @AssertTrue(message = "allowed-origins must contain explicit HTTP(S) origins without a path")
    public boolean isAllowedOriginsValid() {
        return allowedOrigins != null && allowedOrigins.stream().allMatch(origin ->
                origin != null && origin.getHost() != null
                        && ("http".equals(origin.getScheme()) || "https".equals(origin.getScheme()))
                        && origin.getRawPath().isEmpty() && origin.getRawUserInfo() == null
                        && origin.getRawQuery() == null && origin.getRawFragment() == null);
    }
}
