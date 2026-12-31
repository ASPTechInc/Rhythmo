/*
 Rhythmo — Build better habits with rhythm
 https://github.com/ASPTechInc/Rhythmo

 See LICENSE for copyright details.
*/

package com.rhythmo.app.controller;

import java.util.List;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.ValueSource;

import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

class SecurityFilterTest {

    private final SecurityFilter filter = new SecurityFilter(List.of(" Habits.example.com "));

    @ParameterizedTest
    @ValueSource(strings = { "localhost", "127.0.0.1", "192.168.1.20", "[::1]", "web", "my-laptop.local", "HABITS.example.com" })
    void acceptsLocalAndChosenNames(String host) {
        assertTrue(filter.isAllowed(host));
    }

    @ParameterizedTest
    @ValueSource(strings = { "example.com", "evil.habits.example.com", "localhost.example.com", "127.0.0.1.nip.io", "local.com" })
    void refusesNamesOfOtherWebsites(String host) {
        assertFalse(filter.isAllowed(host));
    }
}
