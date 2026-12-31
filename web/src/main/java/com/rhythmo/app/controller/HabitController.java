/*
 Rhythmo — Build better habits with rhythm
 https://github.com/ASPTechInc/Rhythmo

 See LICENSE for copyright details.
*/

package com.rhythmo.app.controller;

import java.time.LocalDate;
import java.util.List;
import org.springframework.format.annotation.DateTimeFormat;
import org.springframework.http.HttpStatus;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.ResponseStatus;
import org.springframework.web.bind.annotation.RestController;
import com.rhythmo.app.model.Habit;
import com.rhythmo.app.model.HabitBackup;
import com.rhythmo.app.model.HabitRequest;
import com.rhythmo.app.model.HabitStatus;
import com.rhythmo.app.model.ImportResult;
import com.rhythmo.app.service.HabitService;

/** The REST API that the web page and the CLI use. docs/md/api.md describes it. */
@RestController
@RequestMapping("/api/habits")
public class HabitController {

    private final HabitService habitService;

    public HabitController(HabitService habitService) {
        this.habitService = habitService;
    }

    @GetMapping
    public List<Habit> getHabits() {
        return habitService.getAllHabits();
    }

    @GetMapping("/{id}")
    public Habit getHabit(@PathVariable Integer id) {
        return habitService.getHabitById(id);
    }

    @GetMapping("/name/{name}")
    public Habit getHabitByName(@PathVariable String name) {
        return habitService.getHabitByName(name);
    }

    @GetMapping("/category/{category}")
    public List<Habit> getHabitsByCategory(@PathVariable String category) {
        return habitService.getHabitsByCategory(category);
    }

    @GetMapping("/status/{status}")
    public List<Habit> getHabitsByStatus(@PathVariable HabitStatus status) {
        return habitService.getHabitsByStatus(status);
    }

    @PostMapping
    @ResponseStatus(HttpStatus.CREATED)
    public Habit createHabit(@RequestBody HabitRequest request) {
        return habitService.createHabit(request);
    }

    /** Adds the habits from a backup file, skipping names that already exist. */
    @PostMapping("/import")
    public ImportResult importHabits(@RequestBody HabitBackup backup) {
        return habitService.importHabits(backup);
    }

    @PutMapping("/{id}")
    public Habit updateHabit(@PathVariable Integer id, @RequestBody HabitRequest request) {
        return habitService.updateHabit(id, request);
    }

    /** Marks a habit as done today or on the given date (YYYY-MM-DD). */
    @PutMapping("/{id}/done")
    public Habit markDone(@PathVariable Integer id,
            @RequestParam(required = false) @DateTimeFormat(iso = DateTimeFormat.ISO.DATE) LocalDate date) {
        return habitService.markDone(id, date == null ? LocalDate.now() : date);
    }

    @DeleteMapping("/{id}")
    @ResponseStatus(HttpStatus.NO_CONTENT)
    public void deleteHabit(@PathVariable Integer id) {
        habitService.deleteHabit(id);
    }
}
