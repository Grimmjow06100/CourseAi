package com.courseai.api.identity.security;

import java.net.URI;
import java.util.List;

import jakarta.servlet.DispatcherType;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.core.env.Environment;
import org.springframework.http.HttpHeaders;
import org.springframework.http.MediaType;
import org.springframework.security.authentication.AuthenticationServiceException;
import org.springframework.security.config.ObjectPostProcessor;
import org.springframework.security.config.annotation.web.builders.HttpSecurity;
import org.springframework.security.config.annotation.web.configurers.AbstractHttpConfigurer;
import org.springframework.security.config.http.SessionCreationPolicy;
import org.springframework.security.oauth2.core.OAuth2AuthenticationException;
import org.springframework.security.oauth2.core.OAuth2Error;
import org.springframework.security.oauth2.server.resource.web.DefaultBearerTokenResolver;
import org.springframework.security.oauth2.server.resource.web.authentication.BearerTokenAuthenticationFilter;
import org.springframework.security.web.AuthenticationEntryPoint;
import org.springframework.security.web.SecurityFilterChain;
import org.springframework.web.cors.CorsConfiguration;
import org.springframework.web.cors.UrlBasedCorsConfigurationSource;

@Configuration(proxyBeanMethods = false)
class ApiSecurityConfiguration {

    @Bean
    SecurityFilterChain apiSecurity(HttpSecurity http, UrlBasedCorsConfigurationSource cors, Environment environment)
            throws Exception {
        var bearer = new DefaultBearerTokenResolver();
        var entryPoint = authenticationEntryPoint();
        return http
                .cors(config -> config.configurationSource(cors))
                .csrf(AbstractHttpConfigurer::disable)
                .requestCache(AbstractHttpConfigurer::disable)
                .sessionManagement(config -> config.sessionCreationPolicy(SessionCreationPolicy.STATELESS))
                .authorizeHttpRequests(config -> {
                    config.dispatcherTypeMatchers(DispatcherType.ERROR).permitAll()
                            .requestMatchers("/health", "/health/live", "/health/ready", "/actuator/health", "/actuator/health/liveness",
                                    "/actuator/health/readiness").permitAll();
                    if (environment.matchesProfiles("dev & !prod")) {
                        config.requestMatchers("/openapi.json", "/v3/api-docs", "/v3/api-docs/**", "/swagger-ui.html",
                                "/swagger-ui/**", "/actuator/info", "/actuator/prometheus").permitAll();
                    }
                    config.requestMatchers("/api/**").authenticated().anyRequest().denyAll();
                })
                .exceptionHandling(config -> config.authenticationEntryPoint(entryPoint))
                .oauth2ResourceServer(config -> config
                        .authenticationEntryPoint(entryPoint)
                        .withObjectPostProcessor(new ObjectPostProcessor<BearerTokenAuthenticationFilter>() {
                            @Override
                            public <T extends BearerTokenAuthenticationFilter> T postProcess(T filter) {
                                filter.setAuthenticationFailureHandler(entryPoint::commence);
                                return filter;
                            }
                        })
                        .bearerTokenResolver(request -> {
                            var headers = request.getHeaders(HttpHeaders.AUTHORIZATION);
                            var token = bearer.resolve(request);
                            if (headers.hasMoreElements()) {
                                headers.nextElement();
                            }
                            if (headers.hasMoreElements() || (token != null && token.length() > 16 * 1024)) {
                                throw new OAuth2AuthenticationException(new OAuth2Error("invalid_token"));
                            }
                            return token;
                        })
                        .jwt(jwt -> jwt.jwtAuthenticationConverter(CognitoJwtConfiguration::toAuthentication)))
                .build();
    }

    @Bean
    UrlBasedCorsConfigurationSource apiCors(CorsProperties properties) {
        var config = new CorsConfiguration();
        config.setAllowedOrigins(properties.allowedOrigins().stream().map(URI::toString).toList());
        config.setAllowedMethods(List.of("GET", "POST", "DELETE", "OPTIONS"));
        config.setAllowedHeaders(List.of("Authorization", "Content-Type", "Idempotency-Key", "Traceparent"));
        config.setExposedHeaders(List.of("X-Request-ID", "Retry-After"));
        config.setAllowCredentials(false);
        config.setMaxAge(600L);
        var source = new UrlBasedCorsConfigurationSource();
        source.registerCorsConfiguration("/api/**", config);
        return source;
    }

    private static AuthenticationEntryPoint authenticationEntryPoint() {
        return (request, response, exception) -> {
            response.setContentType(MediaType.APPLICATION_JSON_VALUE);
            response.setHeader(HttpHeaders.CACHE_CONTROL, "no-store");
            if (exception instanceof AuthenticationServiceException) {
                response.setStatus(HttpServletResponse.SC_SERVICE_UNAVAILABLE);
                response.getWriter().write("""
                        {"code":"authentication_unavailable","message":"authentication is temporarily unavailable"}"""
                );
                return;
            }
            response.setStatus(HttpServletResponse.SC_UNAUTHORIZED);
            response.setHeader(HttpHeaders.WWW_AUTHENTICATE, "Bearer");
            response.getWriter().write("""
                    {"code":"unauthenticated","message":"authentication is required"}
            """);
        };
    }
}
