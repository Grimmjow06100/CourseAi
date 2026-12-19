package com.courseai.api.common.http;

import java.util.Map;

import org.junit.jupiter.api.Test;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.test.web.servlet.setup.MockMvcBuilders;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RestController;

import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

class RequestBodyLimitTests {

    private final MockMvc mvc = MockMvcBuilders.standaloneSetup(new EchoController())
            .setControllerAdvice(new RequestBodyLimit(new HttpProperties(12)))
            .build();

    @Test
    void acceptsAnExactlySizedJsonBody() throws Exception {
        mvc.perform(post("/echo").contentType(MediaType.APPLICATION_JSON).content("{\"k\":\"1234\"}"))
                .andExpect(status().isOk()).andExpect(jsonPath("$.k").value("1234"));
    }

    @Test
    void rejectsExcessBytesEvenWhenJsonAlreadyEnded() throws Exception {
        mvc.perform(post("/echo").contentType(MediaType.APPLICATION_JSON).content("{\"k\":\"1234\"} "))
                .andExpect(status().isPayloadTooLarge()).andExpect(jsonPath("$.code").value("payload_too_large"));
    }

    @RestController
    static class EchoController {
        @PostMapping("/echo")
        Map<String, String> echo(@RequestBody Map<String, String> body) {
            return body;
        }
    }
}
