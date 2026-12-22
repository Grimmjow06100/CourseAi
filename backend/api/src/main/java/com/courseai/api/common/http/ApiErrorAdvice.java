package com.courseai.api.common.http;

import java.util.Locale;

import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpStatus;
import org.springframework.http.HttpStatusCode;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;
import org.springframework.web.context.request.WebRequest;
import org.springframework.web.servlet.mvc.method.annotation.ResponseEntityExceptionHandler;

/** Gives every error, including those Spring MVC raises itself, the {@code ErrorResponse} body of the contract. */
@RestControllerAdvice
class ApiErrorAdvice extends ResponseEntityExceptionHandler {

    record ErrorBody(String code, String message) {}

    @ExceptionHandler(ApiException.class)
    ResponseEntity<ErrorBody> applicationError(ApiException error) {
        return ResponseEntity.status(error.status()).body(new ErrorBody(error.code(), error.getMessage()));
    }

    @Override
    protected ResponseEntity<Object> handleExceptionInternal(Exception error, Object body, HttpHeaders headers,
            HttpStatusCode status, WebRequest request) {
        return super.handleExceptionInternal(error, publicBody(status), headers, status, request);
    }

    private static ErrorBody publicBody(HttpStatusCode code) {
        var status = HttpStatus.resolve(code.value());
        if (status == null || status == HttpStatus.BAD_REQUEST) {
            return new ErrorBody("bad_request", "invalid request");
        }
        return new ErrorBody(status.name().toLowerCase(Locale.ROOT),
                status.getReasonPhrase().toLowerCase(Locale.ROOT));
    }
}
