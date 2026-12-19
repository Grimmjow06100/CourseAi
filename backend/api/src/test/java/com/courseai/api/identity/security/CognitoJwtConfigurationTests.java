package com.courseai.api.identity.security;

import java.time.Clock;
import java.time.Instant;
import java.time.ZoneOffset;

import org.junit.jupiter.api.Test;
import org.springframework.security.core.GrantedAuthority;
import org.springframework.security.oauth2.jwt.Jwt;

import static org.assertj.core.api.Assertions.assertThat;

class CognitoJwtConfigurationTests {

    private static final Clock CLOCK = Clock.fixed(Instant.parse("2026-01-01T12:00:00Z"), ZoneOffset.UTC);

    @Test
    void acceptsAnAccessTokenAndKeepsTheLegacyOwnerIdFormat() {
        var token = token().build();

        assertThat(CognitoJwtConfiguration.accessTokenValidator("test-spa", CLOCK).validate(token).hasErrors()).isFalse();
        assertThat(CognitoJwtConfiguration.toAuthentication(token).getName())
                .isEqualTo("5f00cc72a231f473471d4a19943b66eee56dbe4bf7941015ac4715b72512ebdf");
    }

    @Test
    void rejectsIdTokensAndTokensForAnotherClientOrAnInvalidSubject() {
        var validator = CognitoJwtConfiguration.accessTokenValidator("test-spa", CLOCK);

        assertThat(validator.validate(token().claim("token_use", "id").build()).hasErrors()).isTrue();
        assertThat(validator.validate(token().claim("client_id", "other-spa").build()).hasErrors()).isTrue();
        assertThat(validator.validate(token().subject("test-spa").build()).hasErrors()).isTrue();
        assertThat(validator.validate(token().headers(headers -> headers.remove("kid")).build()).hasErrors()).isTrue();
    }

    @Test
    void acceptsIssuedAtWithinClockSkewAndRejectsFutureTokensBeyondIt() {
        var validator = CognitoJwtConfiguration.accessTokenValidator("test-spa", CLOCK);
        assertThat(validator.validate(token().issuedAt(CLOCK.instant().plusSeconds(15)).build()).hasErrors()).isFalse();
        assertThat(validator.validate(token().issuedAt(CLOCK.instant().plusSeconds(16)).build()).hasErrors()).isTrue();
    }

    @Test
    void mapsAuthoritiesIndependentlyForSuccessiveAuthentications() {
        var first = CognitoJwtConfiguration.toAuthentication(token().claim("scope", "openid courses:read").build());
        var second = CognitoJwtConfiguration.toAuthentication(token().claim("scope", "courses:write").build());

        assertThat(first.getAuthorities()).extracting(GrantedAuthority::getAuthority)
                .containsExactlyInAnyOrder("SCOPE_openid", "SCOPE_courses:read");
        assertThat(second.getAuthorities()).extracting(GrantedAuthority::getAuthority)
                .containsExactly("SCOPE_courses:write");
    }

    private Jwt.Builder token() {
        return Jwt.withTokenValue("example-token").header("alg", "RS256").header("kid", "signing-key")
                .issuer("https://cognito.example.test/pool").subject("learner-123")
                .issuedAt(CLOCK.instant().minusSeconds(10)).expiresAt(CLOCK.instant().plusSeconds(120))
                .claim("token_use", "access").claim("client_id", "test-spa");
    }
}
