/*
 Rhythmo — Build better habits with rhythm
 https://github.com/ASPTechInc/Rhythmo

 See LICENSE for copyright details.
*/

package com.rhythmo.app.repository;

import java.util.List;
import java.util.Optional;
import org.springframework.data.jpa.repository.JpaRepository;
import com.rhythmo.app.model.Habit;
import com.rhythmo.app.model.HabitStatus;

/** Spring Data writes these queries from the method names. */
public interface HabitRepository extends JpaRepository<Habit, Integer> {
    List<Habit> findAllByOrderById();
    List<Habit> findByCategoryNameIgnoreCaseOrderById(String category);
    List<Habit> findByStatusOrderById(HabitStatus status);
    Optional<Habit> findFirstByNameIgnoreCaseOrderById(String name);
}
