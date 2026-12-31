/*
 Rhythmo — Build better habits with rhythm
 https://github.com/ASPTechInc/Rhythmo

 See LICENSE for copyright details.
*/

package com.rhythmo.app.model;

import java.time.LocalDate;
import java.util.Locale;

/**
 * Streak rules. A streak counts consecutive days, weeks (from Monday) or months in which a habit
 * was done, depending on its frequency. cli/model/streak.go has the same rules, so change both.
 */
public final class Streaks {

    private Streaks() {
    }

    /** Numbers the day, week or month that a date falls in. */
    static long period(String frequency, LocalDate date) {
        return switch (frequency == null ? "" : frequency.toLowerCase(Locale.ROOT)) {
            case "weekly" -> Math.floorDiv(date.toEpochDay() + 3, 7L); // 1970-01-01 was a Thursday
            case "monthly" -> date.getYear() * 12L + date.getMonthValue();
            default -> date.toEpochDay();
        };
    }

    /** The streak once a habit is done on a date. */
    static int afterCompletion(String frequency, int streak, LocalDate lastDone, LocalDate date) {
        if (lastDone == null) {
            return 1;
        }
        long gap = period(frequency, date) - period(frequency, lastDone);
        if (gap == 0) { // Doing it twice in one period counts once
            return Math.max(streak, 1);
        }
        return gap == 1 ? streak + 1 : 1; // A longer gap starts a new streak
    }

    /** The streak to show today. It is kept while the current period can still be completed. */
    static int current(String frequency, int streak, LocalDate lastDone, LocalDate today) {
        boolean kept = lastDone != null && period(frequency, today) - period(frequency, lastDone) <= 1;
        return kept ? streak : 0;
    }

    static boolean isDone(String frequency, LocalDate lastDone, LocalDate today) {
        return lastDone != null && period(frequency, lastDone) >= period(frequency, today);
    }
}
