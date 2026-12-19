package com.courseai.api.identity.security;

import java.net.URI;

import jakarta.validation.constraints.AssertTrue;
import jakarta.validation.constraints.NotBlank;
import org.springframework.boot.context.properties.ConfigurationProperties;
import org.springframework.validation.annotation.Validated;

@Validated
@ConfigurationProperties("app.security.cognito")
public record CognitoProperties(URI issuer, @NotBlank String clientId) {

    @AssertTrue(message = "issuer must be an HTTPS URL with a pool path and no trailing slash")
    public boolean isIssuerValid() {
        return issuer != null && "https".equalsIgnoreCase(issuer.getScheme())
                && issuer.getHost() != null && issuer.getRawUserInfo() == null
                && issuer.getRawQuery() == null && issuer.getRawFragment() == null
                && issuer.getPath().length() > 1 && !issuer.getPath().endsWith("/");
    }
}
