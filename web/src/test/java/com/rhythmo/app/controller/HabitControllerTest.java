package com.rhythmo.app.controller;

import com.rhythmo.app.model.Habit;
import com.rhythmo.app.model.HabitCategory;
import com.rhythmo.app.service.HabitService;
import org.junit.jupiter.api.Test;
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.test.web.servlet.MockMvc;

import java.util.List;

import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.*;
import static org.mockito.Mockito.when;

@WebMvcTest(HabitController.class)
class HabitControllerTest {

    @Autowired
    private MockMvc mockMvc;

    @MockitoBean
    private HabitService habitService;

    @Test
    void testGetHabitsByCategory() throws Exception {
        Habit habit = new Habit();
        habit.setId(1);
        habit.setCategory(new HabitCategory("Health"));

        when(habitService.getHabitsByCategory("Health")).thenReturn(List.of(habit));

        mockMvc.perform(get("/api/habits/category/Health"))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$[0].category").value("Health"));
    }
}
