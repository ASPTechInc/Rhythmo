/*
 Rhythmo — Build better habits with rhythm
 https://github.com/ASPTechInc/Rhythmo

 See LICENSE for copyright details.
*/

package com.rhythmo.app.repository;

import java.util.Optional;
import org.springframework.data.jpa.repository.JpaRepository;
import com.rhythmo.app.model.HabitPriority;

public interface HabitPriorityRepository extends JpaRepository<HabitPriority, Integer> {
    Optional<HabitPriority> findFirstByNameIgnoreCase(String name);
}
