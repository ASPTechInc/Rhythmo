/*
 Rhythmo — Build better habits with rhythm
 https://github.com/ASPTechInc/Rhythmo

 See LICENSE for copyright details.
*/

package com.rhythmo.app.controller;

import com.fasterxml.jackson.annotation.JsonProperty;
import java.time.Duration;
import java.time.Instant;
import java.util.regex.Matcher;
import java.util.regex.Pattern;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.http.HttpStatus;
import org.springframework.http.client.SimpleClientHttpRequestFactory;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.client.RestClient;
import org.springframework.web.client.RestClientException;
import org.springframework.web.server.ResponseStatusException;

/**
 * Tells the settings window whether a newer release exists. It never installs anything.
 * Building with NO_UPDATES=1 leaves this class out.
 */
@RestController
public class UpdateController {

    record Release(@JsonProperty("tag_name") String tag, @JsonProperty("html_url") String url) {
    }

    public record Update(String current, String latest, boolean available, String url) {
    }

    private static final Pattern VERSION = Pattern.compile("v?(\\d+)\\.(\\d+)\\.(\\d+)(-.+)?");
    private static final Duration KEEP = Duration.ofHours(1);

    private final RestClient client;
    private final String address;
    private Release latest;
    private Instant checked = Instant.EPOCH;

    public UpdateController(@Value("${rhythmo.releases-url:"
            + "https://api.github.com/repos/ASPTechInc/Rhythmo/releases/latest}") String address) {
        SimpleClientHttpRequestFactory factory = new SimpleClientHttpRequestFactory();
        factory.setConnectTimeout(Duration.ofSeconds(10));
        factory.setReadTimeout(Duration.ofSeconds(10));
        this.client = RestClient.builder().requestFactory(factory).build();
        this.address = address;
    }

    @GetMapping("/api/updates")
    public Update check() {
        Release release = latestRelease();
        String current = AboutController.version();
        return new Update(current, release.tag().replaceFirst("^v", ""), isNewer(release.tag(), current),
                release.url());
    }

    // Keeps the answer for an hour, because GitHub limits how often it can be asked
    private synchronized Release latestRelease() {
        if (latest == null || checked.plus(KEEP).isBefore(Instant.now())) {
            try {
                Release release = client.get().uri(address).header("User-Agent", "rhythmo-web").retrieve()
                        .body(Release.class);
                if (release == null || release.tag() == null || release.url() == null
                        || !release.url().startsWith("https://github.com/")) {
                    throw new RestClientException("Unexpected answer");
                }
                latest = release;
                checked = Instant.now();
            } catch (RestClientException e) {
                throw new ResponseStatusException(HttpStatus.BAD_GATEWAY, "Could not check for updates.", e);
            }
        }
        return latest;
    }

    /** Compares versions such as v1.2.0. Development builds are never told to update. */
    static boolean isNewer(String latest, String current) {
        Matcher a = VERSION.matcher(latest);
        Matcher b = VERSION.matcher(current);
        if (!a.matches() || !b.matches()) {
            return false;
        }
        for (int i = 1; i <= 3; i++) {
            int difference = Integer.compare(Integer.parseInt(a.group(i)), Integer.parseInt(b.group(i)));
            if (difference != 0) {
                return difference > 0;
            }
        }
        return a.group(4) == null && b.group(4) != null; // 1.0.0 is newer than 1.0.0-beta.1
    }
}
