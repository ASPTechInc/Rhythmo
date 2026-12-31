package com.rhythmo.app.model;

import java.time.LocalDate;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;

import static org.junit.jupiter.api.Assertions.assertEquals;

// cli/model/streak_test.go checks the same cases
class StreaksTest {

    @ParameterizedTest
    @CsvSource({
            // frequency, last done, date, streak after completion (from 4), current streak on that date
            "daily,   2026-12-29, 2026-12-29, 4, 4",
            "daily,   2026-12-29, 2026-12-30, 5, 4",
            "daily,   2026-12-28, 2026-12-30, 1, 0",
            "weekly,  2026-12-21, 2026-12-27, 4, 4", // Monday and Sunday of one week
            "weekly,  2026-12-27, 2026-12-28, 5, 4", // Sunday, then Monday
            "weekly,  2026-12-20, 2026-12-28, 1, 0",
            "monthly, 2026-12-01, 2027-01-31, 5, 4",
            "monthly, 2026-11-30, 2027-01-01, 1, 0",
    })
    void followsTheFrequency(String frequency, LocalDate lastDone, LocalDate date, int after, int current) {
        assertEquals(after, Streaks.afterCompletion(frequency, 4, lastDone, date));
        assertEquals(current, Streaks.current(frequency, 4, lastDone, date));
    }
}
