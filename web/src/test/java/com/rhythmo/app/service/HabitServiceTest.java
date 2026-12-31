package com.rhythmo.app.service;

import com.rhythmo.app.model.Habit;
import com.rhythmo.app.model.HabitRequest;
import com.rhythmo.app.repository.HabitCategoryRepository;
import com.rhythmo.app.repository.HabitPriorityRepository;
import com.rhythmo.app.repository.HabitRepository;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.web.server.ResponseStatusException;

import java.time.LocalDate;
import java.util.Optional;

import static org.mockito.Mockito.*;
import static org.junit.jupiter.api.Assertions.*;

class HabitServiceTest {

    private HabitService habitService;
    private HabitRepository habitRepository;

    @BeforeEach
    void setUp() {
        habitRepository = mock(HabitRepository.class);
        habitService = new HabitService(habitRepository, mock(HabitCategoryRepository.class),
                mock(HabitPriorityRepository.class));
        when(habitRepository.saveAndFlush(any(Habit.class))).thenAnswer(call -> call.getArgument(0));
    }

    private Habit existingHabit() {
        Habit habit = new Habit();
        habit.setId(1);
        habit.setName("Test Habit");
        habit.setStartDate(LocalDate.now().minusDays(10));
        when(habitRepository.findById(1)).thenReturn(Optional.of(habit));
        return habit;
    }

    private static HabitRequest frequency(String frequency) {
        return new HabitRequest(null, null, null, null, null, frequency, null, null, null, null, null);
    }

    @Test
    void testGetHabitByIdReturnsHabit() {
        existingHabit();
        assertEquals("Test Habit", habitService.getHabitById(1).getName());
    }

    @Test
    void testUpdateKeepsFieldsLeftOut() {
        existingHabit();
        Habit result = habitService.updateHabit(1, frequency("Weekly"));
        assertEquals("weekly", result.getFrequency());
        assertEquals("Test Habit", result.getName());
    }

    @Test
    void testUnknownFrequencyIsRejected() {
        existingHabit();
        assertThrows(ResponseStatusException.class, () -> habitService.updateHabit(1, frequency("hourly")));
    }

    @Test
    void testMarkDoneContinuesStreakAndRejectsWrongDates() {
        Habit habit = existingHabit();
        LocalDate today = LocalDate.now();

        habitService.markDone(1, today.minusDays(1));
        habitService.markDone(1, today);
        habitService.markDone(1, today); // Twice on the same day counts once
        assertEquals(2, habit.getStreak());

        assertThrows(ResponseStatusException.class, () -> habitService.markDone(1, today.plusDays(1)));
        assertThrows(ResponseStatusException.class, () -> habitService.markDone(1, today.minusDays(5)));
        assertEquals(today, habit.getLastDone());
    }

    @Test
    void testMissingHabitsAreReported() {
        assertThrows(ResponseStatusException.class, () -> habitService.getHabitById(9));
        assertThrows(ResponseStatusException.class, () -> habitService.getHabitByName("None"));
        assertThrows(ResponseStatusException.class, () -> habitService.deleteHabit(9));
        verify(habitRepository, never()).delete(any());
    }

    @Test
    void testEndDateBeforeStartDateIsRejected() {
        HabitRequest request = new HabitRequest("A", null, null, null, null, null, null, null,
                LocalDate.of(2026, 1, 2), LocalDate.of(2026, 1, 1), null);
        assertThrows(ResponseStatusException.class, () -> habitService.createHabit(request));
    }
}
