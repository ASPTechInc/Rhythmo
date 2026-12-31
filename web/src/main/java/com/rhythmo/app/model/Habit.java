/*
 Rhythmo — Build better habits with rhythm
 https://github.com/ASPTechInc/Rhythmo

 See LICENSE for copyright details.
*/

package com.rhythmo.app.model;

import com.fasterxml.jackson.annotation.JsonIgnore;
import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.Enumerated;
import jakarta.persistence.EnumType;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import jakarta.persistence.JoinColumn;
import jakarta.persistence.ManyToOne;
import jakarta.persistence.PreUpdate;
import jakarta.persistence.Table;
import java.time.LocalDate;
import java.time.LocalDateTime;
import java.time.LocalTime;
import org.hibernate.annotations.JdbcTypeCode;
import org.hibernate.type.SqlTypes;

/** A row of the habits table created by scripts/init.sql. */
@Entity
@Table(name = "habits")
public class Habit {

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    private Integer id;

    @Column(nullable = false, length = 100)
    private String name;

    @Column(columnDefinition = "TEXT")
    private String description;

    @ManyToOne
    @JoinColumn(name = "category_id")
    private HabitCategory category;

    @ManyToOne
    @JoinColumn(name = "priority")
    private HabitPriority priority;

    @Enumerated(EnumType.STRING)
    @JdbcTypeCode(SqlTypes.NAMED_ENUM)
    private HabitStatus status = HabitStatus.active;

    @Column(nullable = false, length = 50)
    private String frequency = "daily";

    @Column(name = "reminder_time")
    private LocalTime reminder;

    private Integer streak = 0;

    // PostgreSQL stores unquoted names such as startDate in lower case
    @Column(name = "startdate", nullable = false)
    private LocalDate startDate;

    @Column(name = "enddate")
    private LocalDate endDate;

    @Column(name = "lastdone")
    private LocalDate lastDone;

    @Column(name = "created_at", updatable = false)
    private LocalDateTime createdAt = LocalDateTime.now();

    @Column(name = "updated_at")
    private LocalDateTime updatedAt = LocalDateTime.now();

    @PreUpdate
    void touch() {
        updatedAt = LocalDateTime.now();
    }

    /** Records a completion and works out the new streak. */
    public void markDone(LocalDate date) {
        streak = Streaks.afterCompletion(frequency, getStoredStreak(), lastDone, date);
        lastDone = date;
    }

    /** The streak as of today: 0 once a whole day, week or month has been missed. */
    public int getStreak() {
        return Streaks.current(frequency, getStoredStreak(), lastDone, LocalDate.now());
    }

    /** The streak as of the last completion, which is what the database holds. */
    @JsonIgnore
    public int getStoredStreak() {
        return streak == null ? 0 : streak;
    }

    /** Whether the habit has been done in the current day, week or month. */
    public boolean isDone() {
        return Streaks.isDone(frequency, lastDone, LocalDate.now());
    }

    public void setStreak(int streak) {
        this.streak = streak;
    }

    public Integer getId() {
        return id;
    }

    public void setId(Integer id) {
        this.id = id;
    }

    public String getName() {
        return name;
    }

    public void setName(String name) {
        this.name = name;
    }

    public String getDescription() {
        return description;
    }

    public void setDescription(String description) {
        this.description = description;
    }

    public String getCategory() {
        return category == null ? null : category.getName();
    }

    public void setCategory(HabitCategory category) {
        this.category = category;
    }

    public String getPriority() {
        return priority == null ? null : priority.getName();
    }

    public void setPriority(HabitPriority priority) {
        this.priority = priority;
    }

    public HabitStatus getStatus() {
        return status;
    }

    public void setStatus(HabitStatus status) {
        this.status = status;
    }

    public String getFrequency() {
        return frequency;
    }

    public void setFrequency(String frequency) {
        this.frequency = frequency;
    }

    public LocalTime getReminder() {
        return reminder;
    }

    public void setReminder(LocalTime reminder) {
        this.reminder = reminder;
    }

    public LocalDate getStartDate() {
        return startDate;
    }

    public void setStartDate(LocalDate startDate) {
        this.startDate = startDate;
    }

    public LocalDate getEndDate() {
        return endDate;
    }

    public void setEndDate(LocalDate endDate) {
        this.endDate = endDate;
    }

    public LocalDate getLastDone() {
        return lastDone;
    }

    public void setLastDone(LocalDate lastDone) {
        this.lastDone = lastDone;
    }

    public LocalDateTime getCreatedAt() {
        return createdAt;
    }

    public LocalDateTime getUpdatedAt() {
        return updatedAt;
    }

    @Override
    public boolean equals(Object o) {
        return this == o || (o instanceof Habit other && id != null && id.equals(other.id));
    }

    @Override
    public int hashCode() {
        return Habit.class.hashCode(); // The id changes when a new habit is saved
    }

    @Override
    public String toString() {
        return "Habit{id=" + id + ", name='" + name + "'}";
    }
}
