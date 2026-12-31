/*
 Rhythmo — Build better habits with rhythm
 https://github.com/ASPTechInc/Rhythmo

 See LICENSE for copyright details.
*/

package com.rhythmo.app.model;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import jakarta.persistence.Table;

/** A category, such as Health. New ones are created when a habit uses them. */
@Entity
@Table(name = "habit_categories")
public class HabitCategory {

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    private Integer id;

    @Column(nullable = false, unique = true, length = 100)
    private String name;

    protected HabitCategory() { // Needed by Hibernate
    }

    public HabitCategory(String name) {
        this.name = name;
    }

    public Integer getId() {
        return id;
    }

    public String getName() {
        return name;
    }
}
