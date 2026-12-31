/*
 Rhythmo — Build better habits with rhythm
 https://github.com/ASPTechInc/Rhythmo

 See LICENSE for copyright details.
*/

package com.rhythmo.app.model;

import java.time.LocalDate;
import java.time.LocalTime;

/** The fields a client can send. When updating a habit, fields left out keep their value. */
public record HabitRequest(
        String name,
        String description,
        String category,
        String priority,
        HabitStatus status,
        String frequency,
        LocalTime reminder,
        Integer streak,
        LocalDate startDate,
        LocalDate endDate,
        LocalDate lastDone) {
}
