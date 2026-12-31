// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package cmd

import (
	"testing"
	"time"

	"github.com/ASPTechInc/Rhythmo/cli/model"
)

func TestParseDate(t *testing.T) {
	for _, text := range []string{"01-10-2025", "2025-10-01"} {
		date, err := parseDate(text)
		if err != nil || date.Format(time.DateOnly) != "2025-10-01" {
			t.Errorf("parseDate(%q) = %v, %v", text, date, err)
		}
	}
	for _, text := range []string{"", "31-02-2025", "tomorrow"} {
		if _, err := parseDate(text); err == nil {
			t.Errorf("parseDate(%q) should fail", text)
		}
	}
}

func TestParseID(t *testing.T) {
	if id, err := parseID("3"); err != nil || id != 3 {
		t.Errorf("parseID(3) = %d, %v", id, err)
	}
	for _, text := range []string{"0", "-1", "abc"} {
		if _, err := parseID(text); err == nil {
			t.Errorf("parseID(%q) should fail", text)
		}
	}
}

func TestStreakText(t *testing.T) {
	if got := streakText(model.Habit{Frequency: "weekly", Streak: 1}); got != "1 week" {
		t.Errorf("got %q", got)
	}
	if got := streakText(model.Habit{Frequency: "daily", Streak: 0}); got != "0 days" {
		t.Errorf("got %q", got)
	}
}
