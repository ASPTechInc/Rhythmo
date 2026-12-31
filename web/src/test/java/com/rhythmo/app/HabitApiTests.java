/*
 Rhythmo — Build better habits with rhythm
 https://github.com/ASPTechInc/Rhythmo

 See LICENSE for copyright details.
*/

package com.rhythmo.app;

import com.rhythmo.app.model.HabitPriority;
import com.rhythmo.app.repository.HabitPriorityRepository;
import jakarta.servlet.RequestDispatcher;
import java.time.LocalDate;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.webmvc.test.autoconfigure.AutoConfigureMockMvc;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.transaction.annotation.Transactional;

import static org.hamcrest.Matchers.containsString;
import static org.hamcrest.Matchers.hasItem;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.*;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.*;

/** Runs requests through the whole application and a database: H2 or PostgreSQL with scripts/test-db.sh. */
@SpringBootTest
@AutoConfigureMockMvc
@Transactional
class HabitApiTests {

    @Autowired
    private MockMvc mockMvc;

    @Autowired
    private HabitPriorityRepository priorities;

    @Test
    void habitCanBeCreatedCompletedAndDeleted() throws Exception {
        // Already there when the tests run on the tables from scripts/init.sql
        priorities.findFirstByNameIgnoreCase("High").orElseGet(() -> priorities.save(new HabitPriority("High")));
        String location = "/api/habits/name/Stretch";

        mockMvc.perform(post("/api/habits").contentType(MediaType.APPLICATION_JSON).content("""
                {"name": "Stretch", "category": "Health", "priority": "high", "reminder": "08:00"}"""))
                .andExpect(status().isCreated())
                .andExpect(jsonPath("$.frequency").value("daily"))
                .andExpect(jsonPath("$.status").value("active"))
                .andExpect(jsonPath("$.priority").value("High"))
                .andExpect(jsonPath("$.streak").value(0))
                .andExpect(jsonPath("$.done").value(false));

        String json = mockMvc.perform(get(location)).andExpect(status().isOk())
                .andReturn().getResponse().getContentAsString();
        String id = json.replaceAll("(?s).*\"id\":(\\d+).*", "$1");

        mockMvc.perform(put("/api/habits/" + id + "/done"))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.streak").value(1))
                .andExpect(jsonPath("$.done").value(true));
        mockMvc.perform(get("/api/habits/category/health")).andExpect(jsonPath("$[*].name").value(hasItem("Stretch")));
        mockMvc.perform(get("/api/habits/status/active")).andExpect(jsonPath("$[*].name").value(hasItem("Stretch")));

        mockMvc.perform(put("/api/habits/" + id).contentType(MediaType.APPLICATION_JSON).content("{\"category\": \"\"}"))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.category").isEmpty())
                .andExpect(jsonPath("$.priority").value("High"));

        mockMvc.perform(delete("/api/habits/" + id)).andExpect(status().isNoContent());
        mockMvc.perform(get("/api/habits/" + id))
                .andExpect(status().isNotFound())
                .andExpect(jsonPath("$.detail").value(containsString("No habit")));
    }

    @Test
    void invalidRequestsGetJsonErrors() throws Exception {
        for (String body : new String[] { "{}", "{\"name\": \" \"}", "{\"name\": \"A\", \"status\": \"done\"}",
                "{\"name\": \"A\", \"priority\": \"urgent\"}", "{\"name\": \"A\", \"streak\": -1}",
                "{\"name\": \"" + "A".repeat(101) + "\"}", "{\"name\": \"A\", \"category\": \"" + "B".repeat(101) + "\"}",
                "{\"name\": \"A\", \"lastDone\": \"2999-01-01\"}", "{\"name\": \"A\", \"reminder\": \"25:00\"}", "not json" }) {
            mockMvc.perform(post("/api/habits").contentType(MediaType.APPLICATION_JSON).content(body))
                    .andExpect(status().isBadRequest())
                    .andExpect(jsonPath("$.status").value(400));
        }
        mockMvc.perform(get("/api/habits/one")).andExpect(status().isBadRequest());
        mockMvc.perform(get("/api/habits/status/finished")).andExpect(status().isBadRequest());
    }

    @Test
    void everyFieldCanBeSavedAndChanged() throws Exception {
        String json = mockMvc.perform(post("/api/habits").contentType(MediaType.APPLICATION_JSON).content("""
                {"name": " Swim ", "description": "Ten lengths", "frequency": "MONTHLY", "status": "paused",
                 "reminder": "18:30", "startDate": "2026-01-01", "endDate": "2026-12-31"}"""))
                .andExpect(status().isCreated()).andReturn().getResponse().getContentAsString();
        String address = "/api/habits/" + json.replaceAll("(?s).*\"id\":(\\d+).*", "$1");

        mockMvc.perform(put(address).contentType(MediaType.APPLICATION_JSON).content("""
                {"description": "Twenty lengths", "status": "active"}""")).andExpect(status().isOk());
        mockMvc.perform(get(address))
                .andExpect(jsonPath("$.name").value("Swim"))
                .andExpect(jsonPath("$.description").value("Twenty lengths"))
                .andExpect(jsonPath("$.frequency").value("monthly"))
                .andExpect(jsonPath("$.status").value("active"))
                .andExpect(jsonPath("$.reminder").value("18:30:00"))
                .andExpect(jsonPath("$.startDate").value("2026-01-01"))
                .andExpect(jsonPath("$.endDate").value("2026-12-31"));
        mockMvc.perform(get("/api/habits")).andExpect(jsonPath("$[*].name").value(hasItem("Swim")));
        mockMvc.perform(put(address + "/done?date=2026-13-01")).andExpect(status().isBadRequest());
    }

    /** Browsers let any website send plain text or a form, but must ask first before sending JSON. */
    @Test
    void otherWebsitesCannotAddHabits() throws Exception {
        for (MediaType type : new MediaType[] { MediaType.TEXT_PLAIN, MediaType.APPLICATION_FORM_URLENCODED }) {
            mockMvc.perform(post("/api/habits").contentType(type).content("{\"name\": \"Unwanted\"}"))
                    .andExpect(status().isUnsupportedMediaType());
        }
        mockMvc.perform(options("/api/habits").header("Origin", "https://example.com")
                .header("Access-Control-Request-Method", "POST"))
                .andExpect(header().doesNotExist("Access-Control-Allow-Origin"));
        mockMvc.perform(get("/api/habits").with(request -> {
            request.setServerName("example.com");
            return request;
        })).andExpect(status().isForbidden()).andExpect(content().string(containsString("ALLOWED_HOSTS")));
    }

    @Test
    void pagesCannotBePutInAFrame() throws Exception {
        mockMvc.perform(get("/")).andExpect(header().string("X-Frame-Options", "DENY"))
                .andExpect(header().string("X-Content-Type-Options", "nosniff"))
                .andExpect(content().string(containsString("Content-Security-Policy")));
    }

    @Test
    void errorPagesExplainTheProblem() throws Exception {
        mockMvc.perform(get("/error").requestAttr(RequestDispatcher.ERROR_STATUS_CODE, 404))
                .andExpect(content().string(containsString("Page Not Found")));
        mockMvc.perform(get("/error").requestAttr(RequestDispatcher.ERROR_STATUS_CODE, 500))
                .andExpect(content().string(containsString("database is running")));
        mockMvc.perform(get("/error").requestAttr(RequestDispatcher.ERROR_STATUS_CODE, 403))
                .andExpect(content().string(containsString("Something went wrong")));
        mockMvc.perform(get("/error")).andExpect(content().string(containsString("Something went wrong")));
    }

    private void importing(String habits, int imported, int skipped) throws Exception {
        mockMvc.perform(post("/api/habits/import").contentType(MediaType.APPLICATION_JSON)
                .content("{\"app\": \"rhythmo\", \"version\": 1, \"habits\": " + habits + "}"))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.imported").value(imported))
                .andExpect(jsonPath("$.skipped").value(skipped));
    }

    @Test
    void importAddsNewHabitsAndSkipsExistingOnes() throws Exception {
        String today = LocalDate.now().toString();
        String backup = """
                [{"id": 40, "name": "Backup one", "streak": 5, "done": true, "lastDone": "%s", "category": "Backups"},
                 {"name": "Backup two", "frequency": "weekly"}, {"name": "BACKUP TWO"}]""".formatted(today);
        importing(backup, 2, 1);
        importing(backup, 0, 3);
        importing("[]", 0, 0);

        mockMvc.perform(get("/api/habits/name/Backup one"))
                .andExpect(jsonPath("$.streak").value(5))
                .andExpect(jsonPath("$.lastDone").value(today))
                .andExpect(jsonPath("$.category").value("Backups"));
    }

    @Test
    void importRefusesInvalidFiles() throws Exception {
        for (String body : new String[] { "{}", "[]", "{\"version\": 2, \"habits\": []}", "{\"version\": 1}",
                "{\"version\": 1, \"encryption\": {\"cipher\": \"AES-256-GCM\"}, \"data\": \"AAAA\"}",
                "{\"version\": 1, \"habits\": [null]}", "{\"version\": 1, \"habits\": [{\"name\": \"A\", \"frequency\": \"hourly\"}]}",
                "{\"version\": 1, \"habits\": [{\"name\": \"A\", \"lastDone\": \"2999-01-01\"}]}" }) {
            mockMvc.perform(post("/api/habits/import").contentType(MediaType.APPLICATION_JSON).content(body))
                    .andExpect(status().isBadRequest());
        }
    }

    @Test
    void homePageLoads() throws Exception {
        mockMvc.perform(get("/")).andExpect(status().isOk()).andExpect(content().string(containsString("Rhythmo")));
    }

    @Test
    void settingsWindowHasItsDocuments() throws Exception {
        mockMvc.perform(get("/about/version.json")).andExpect(jsonPath("$.version").value("development"));
        mockMvc.perform(get("/about/CHANGELOG.md")).andExpect(status().isOk());
        mockMvc.perform(get("/about/PRIVACY_POLICY.md")).andExpect(status().isOk());
        mockMvc.perform(get("/about/LICENSE.txt")).andExpect(status().isOk())
                .andExpect(content().string(containsString("MIT License")));
    }
}
