/*
 Rhythmo — Build better habits with rhythm
 https://github.com/ASPTechInc/Rhythmo

 See LICENSE for copyright details.
*/

package com.rhythmo.app.service;

import java.time.LocalDate;
import java.util.HashSet;
import java.util.List;
import java.util.Locale;
import java.util.Set;
import org.springframework.http.HttpStatus;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import org.springframework.web.server.ResponseStatusException;
import com.rhythmo.app.model.Habit;
import com.rhythmo.app.model.HabitBackup;
import com.rhythmo.app.model.HabitCategory;
import com.rhythmo.app.model.HabitRequest;
import com.rhythmo.app.model.HabitStatus;
import com.rhythmo.app.model.ImportResult;
import com.rhythmo.app.repository.HabitCategoryRepository;
import com.rhythmo.app.repository.HabitPriorityRepository;
import com.rhythmo.app.repository.HabitRepository;

/** Finds, checks and saves habits. Every change goes through apply(), so the rules are in one place. */
@Service
public class HabitService {

    private static final Set<String> FREQUENCIES = Set.of("daily", "weekly", "monthly");

    private final HabitRepository habits;
    private final HabitCategoryRepository categories;
    private final HabitPriorityRepository priorities;

    public HabitService(HabitRepository habits, HabitCategoryRepository categories,
            HabitPriorityRepository priorities) {
        this.habits = habits;
        this.categories = categories;
        this.priorities = priorities;
    }

    // Get
    public List<Habit> getAllHabits() {
        return habits.findAllByOrderById();
    }

    public Habit getHabitById(Integer id) {
        return habits.findById(id).orElseThrow(() -> notFound("No habit has the ID " + id + "."));
    }

    public Habit getHabitByName(String name) {
        return habits.findFirstByNameIgnoreCaseOrderById(name)
                .orElseThrow(() -> notFound("No habit is called '" + name + "'."));
    }

    public List<Habit> getHabitsByCategory(String category) {
        return habits.findByCategoryNameIgnoreCaseOrderById(category);
    }

    public List<Habit> getHabitsByStatus(HabitStatus status) {
        return habits.findByStatusOrderById(status);
    }

    // Create
    @Transactional
    public Habit createHabit(HabitRequest request) {
        Habit habit = new Habit();
        habit.setStartDate(LocalDate.now());
        apply(request, habit);
        return habits.save(habit);
    }

    /** Adds every new habit in a backup or none of them if one is not valid. */
    @Transactional
    public ImportResult importHabits(HabitBackup backup) {
        if (backup.encryption() != null) {
            // The server never gets the password, so the web page and the CLI decrypt a file before sending it
            throw badRequest("This backup is encrypted. Import it on the web page or with the CLI.");
        }
        if (backup.version() == null || backup.version() != HabitBackup.VERSION || backup.habits() == null) {
            throw badRequest("This is not a Rhythmo backup file or it is from a newer version.");
        }
        // Also catches names that appear twice in the file, because each one is added as it is read
        Set<String> names = new HashSet<>();
        for (Habit habit : habits.findAll()) {
            names.add(habit.getName().toLowerCase(Locale.ROOT));
        }

        int imported = 0;
        for (int i = 0; i < backup.habits().size(); i++) {
            HabitRequest request = backup.habits().get(i);
            if (request == null || request.name() == null) {
                throw badRequest("Habit " + (i + 1) + ": The name is required.");
            }
            if (!names.add(request.name().strip().toLowerCase(Locale.ROOT))) {
                continue;
            }
            try {
                createHabit(request);
            } catch (ResponseStatusException e) {
                throw badRequest("Habit " + (i + 1) + ": " + e.getReason());
            }
            imported++;
        }
        return new ImportResult(imported, backup.habits().size() - imported);
    }

    // Update
    @Transactional
    public Habit updateHabit(Integer id, HabitRequest request) {
        Habit habit = getHabitById(id);
        apply(request, habit);
        return habits.saveAndFlush(habit);
    }

    @Transactional
    public Habit markDone(Integer id, LocalDate date) {
        Habit habit = getHabitById(id);
        if (date.isAfter(LocalDate.now())) {
            throw badRequest("A habit cannot be marked as done for a future date.");
        }
        if (habit.getLastDone() != null && date.isBefore(habit.getLastDone())) {
            throw badRequest("This habit was already marked as done on " + habit.getLastDone()
                    + ", so an earlier date cannot be added.");
        }
        habit.markDone(date);
        return habits.saveAndFlush(habit);
    }

    // Delete
    @Transactional
    public void deleteHabit(Integer id) {
        habits.delete(getHabitById(id));
    }

    /** Copies the fields that were sent to a habit. A field that is null was left out, so it stays the same. */
    private void apply(HabitRequest request, Habit habit) {
        if (request.name() != null) {
            habit.setName(request.name().strip());
        }
        if (habit.getName() == null || habit.getName().isEmpty() || habit.getName().length() > 100) {
            throw badRequest("The name is required and can have up to 100 characters.");
        }
        if (request.frequency() != null) {
            String frequency = request.frequency().toLowerCase(Locale.ROOT);
            if (!FREQUENCIES.contains(frequency)) {
                throw badRequest("The frequency must be daily, weekly or monthly.");
            }
            habit.setFrequency(frequency);
        }
        if (request.streak() != null) {
            if (request.streak() < 0) {
                throw badRequest("The streak cannot be negative.");
            }
            habit.setStreak(request.streak());
        }
        if (request.description() != null) {
            habit.setDescription(request.description());
        }
        if (request.status() != null) {
            habit.setStatus(request.status());
        }
        if (request.reminder() != null) {
            habit.setReminder(request.reminder());
        }
        if (request.lastDone() != null) {
            // Allow one day, because the client can be in a time zone ahead of the server
            if (request.lastDone().isAfter(LocalDate.now().plusDays(1))) {
                throw badRequest("The last completion cannot be in the future.");
            }
            habit.setLastDone(request.lastDone());
        }
        if (request.startDate() != null) {
            habit.setStartDate(request.startDate());
        }
        if (request.endDate() != null) {
            habit.setEndDate(request.endDate());
        }
        if (habit.getEndDate() != null && habit.getEndDate().isBefore(habit.getStartDate())) {
            throw badRequest("The end date cannot be before the start date.");
        }
        if (request.priority() != null) {
            // An empty priority or category removes it
            habit.setPriority(request.priority().isBlank() ? null : priorities.findFirstByNameIgnoreCase(request.priority().strip())
                    .orElseThrow(() -> badRequest("The priority must be low, medium or high.")));
        }
        if (request.category() != null) {
            String category = request.category().strip();
            if (category.length() > 100) {
                throw badRequest("The category can have up to 100 characters.");
            }
            habit.setCategory(category.isEmpty() ? null : categories.findFirstByNameIgnoreCase(category)
                    .orElseGet(() -> categories.save(new HabitCategory(category))));
        }
    }

    private static ResponseStatusException notFound(String message) {
        return new ResponseStatusException(HttpStatus.NOT_FOUND, message);
    }

    private static ResponseStatusException badRequest(String message) {
        return new ResponseStatusException(HttpStatus.BAD_REQUEST, message);
    }
}
