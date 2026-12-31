package com.rhythmo.app.controller;

import com.sun.net.httpserver.HttpServer;
import java.net.InetAddress;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.util.concurrent.atomic.AtomicInteger;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;
import org.springframework.web.server.ResponseStatusException;

import static org.junit.jupiter.api.Assertions.*;

class UpdateControllerTest {

    @ParameterizedTest
    @CsvSource({ "v1.2.0, 1.1.9, true", "v1.10.0, 1.9.0, true", "v2.0.0, 1.9.9, true", "v1.0.0, 1.0.0, false",
            "v1.0.0, 1.1.0, false", "v1.0.0, 1.0.0-beta.1, true", "v1.0.0-beta.1, 1.0.0, false",
            "v1.0.0, development, false", "nightly, 1.0.0, false" })
    void comparesVersions(String latest, String current, boolean newer) {
        assertEquals(newer, UpdateController.isNewer(latest, current));
    }

    private void withGitHub(int status, String body, java.util.function.BiConsumer<UpdateController, AtomicInteger> test)
            throws Exception {
        AtomicInteger requests = new AtomicInteger();
        HttpServer server = HttpServer.create(new InetSocketAddress(InetAddress.getLoopbackAddress(), 0), 0);
        server.createContext("/", exchange -> {
            requests.incrementAndGet();
            byte[] bytes = body.getBytes(StandardCharsets.UTF_8);
            exchange.getResponseHeaders().set("Content-Type", "application/json");
            exchange.sendResponseHeaders(status, bytes.length);
            exchange.getResponseBody().write(bytes);
            exchange.close();
        });
        server.start();
        try {
            test.accept(new UpdateController("http://127.0.0.1:" + server.getAddress().getPort()), requests);
        } finally {
            server.stop(0);
        }
    }

    @Test
    void asksGitHubOnceAnHour() throws Exception {
        withGitHub(200, "{\"tag_name\": \"v1.2.0\", \"html_url\": \"https://github.com/a\", \"draft\": false}", (updates, requests) -> {
            assertEquals("1.2.0", updates.check().latest());
            assertEquals("https://github.com/a", updates.check().url());
            assertEquals(1, requests.get());
        });
    }

    @Test
    void reportsProblems() throws Exception {
        for (String body : new String[] { "{}", "{\"tag_name\": \"v1.2.0\", \"html_url\": \"javascript:alert(1)\"}" }) {
            withGitHub(200, body, (updates, requests) -> assertThrows(ResponseStatusException.class, updates::check));
        }
        withGitHub(404, "{}", (updates, requests) -> assertThrows(ResponseStatusException.class, updates::check));
    }
}
