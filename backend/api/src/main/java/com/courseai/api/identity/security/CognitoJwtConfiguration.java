package com.courseai.api.identity.security;

import java.net.MalformedURLException;
import java.net.URI;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.time.Clock;
import java.time.Duration;
import java.util.HexFormat;

import com.nimbusds.jose.jwk.source.JWKSourceBuilder;
import com.nimbusds.jose.proc.SecurityContext;
import com.nimbusds.jose.util.DefaultResourceRetriever;

import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.security.oauth2.core.DelegatingOAuth2TokenValidator;
import org.springframework.security.oauth2.core.OAuth2Error;
import org.springframework.security.oauth2.core.OAuth2TokenValidator;
import org.springframework.security.oauth2.core.OAuth2TokenValidatorResult;
import org.springframework.security.oauth2.jose.jws.SignatureAlgorithm;
import org.springframework.security.oauth2.jwt.Jwt;
import org.springframework.security.oauth2.jwt.JwtDecoder;
import org.springframework.security.oauth2.jwt.JwtIssuerValidator;
import org.springframework.security.oauth2.jwt.JwtTimestampValidator;
import org.springframework.security.oauth2.jwt.NimbusJwtDecoder;
import org.springframework.security.oauth2.server.resource.authentication.JwtAuthenticationToken;
import org.springframework.security.oauth2.server.resource.authentication.JwtGrantedAuthoritiesConverter;

@Configuration(proxyBeanMethods = false)
class CognitoJwtConfiguration {

    private static final Duration CLOCK_SKEW = Duration.ofSeconds(15);
    private static final JwtGrantedAuthoritiesConverter AUTHORITIES_CONVERTER = new JwtGrantedAuthoritiesConverter();

    @Bean
    Clock clock() {
        return Clock.systemUTC();
    }

    @Bean
    JwtDecoder cognitoJwtDecoder(CognitoProperties properties, Clock clock) throws MalformedURLException {
        var jwksUri = URI.create(properties.issuer() + "/.well-known/jwks.json").toURL();
        var resourceRetriever = new DefaultResourceRetriever(5_000, 5_000, 1_048_576);
        var jwkSource = JWKSourceBuilder.<SecurityContext>create(jwksUri, resourceRetriever).build();
        var decoder = NimbusJwtDecoder.withJwkSource(jwkSource)
                .jwsAlgorithm(SignatureAlgorithm.RS256)
                .build();
        var timestamps = new JwtTimestampValidator(CLOCK_SKEW);
        timestamps.setClock(clock);
        decoder.setJwtValidator(new DelegatingOAuth2TokenValidator<>(
                new JwtIssuerValidator(properties.issuer().toString()),
                timestamps,
                accessTokenValidator(properties.clientId(), clock)));
        return decoder;
    }

    static OAuth2TokenValidator<Jwt> accessTokenValidator(String clientId, Clock clock) {
        return jwt -> {
            var subject = jwt.getSubject();
            var keyId = jwt.getHeaders().get("kid");
            if ("access".equals(jwt.getClaims().get("token_use"))
                    && clientId.equals(jwt.getClaims().get("client_id"))
                    && jwt.getExpiresAt() != null && jwt.getIssuedAt() != null
                    && !jwt.getIssuedAt().isAfter(clock.instant().plus(CLOCK_SKEW))
                    && subject != null && !subject.isBlank() && subject.equals(subject.strip())
                    && !clientId.equals(subject) && keyId instanceof String id && !id.isBlank()) {
                return OAuth2TokenValidatorResult.success();
            }
            return OAuth2TokenValidatorResult.failure(
                    new OAuth2Error("invalid_token", "Invalid Cognito access token claims", null));
        };
    }

    static JwtAuthenticationToken toAuthentication(Jwt jwt) {
        // Keep the owner identifier compatible with the Go API and its stored records.
        var ownerKey = jwt.getClaimAsString("iss") + '\0' + jwt.getSubject();
        try {
            var digest = MessageDigest.getInstance("SHA-256").digest(ownerKey.getBytes(StandardCharsets.UTF_8));
            return new JwtAuthenticationToken(jwt, AUTHORITIES_CONVERTER.convert(jwt),
                    HexFormat.of().formatHex(digest));
        } catch (NoSuchAlgorithmException exception) {
            throw new IllegalStateException("SHA-256 is required", exception);
        }
    }
}
