// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package model

import (
	"testing"
	"time"
)

// StreaksTest.java in the web application checks the same cases.
func TestStreaks(t *testing.T) {
	const streak = 4
	tests := []struct {
		frequency, lastDone, date string
		after, current            int
	}{
		{"daily", "2026-12-29", "2026-12-29", 4, 4},
		{"daily", "2026-12-29", "2026-12-30", 5, 4},
		{"daily", "2026-12-28", "2026-12-30", 1, 0},
		{"weekly", "2026-12-21", "2026-12-27", 4, 4}, // Monday and Sunday of one week
		{"weekly", "2026-12-27", "2026-12-28", 5, 4}, // Sunday, then Monday
		{"weekly", "2026-12-20", "2026-12-28", 1, 0},
		{"monthly", "2026-12-01", "2027-01-31", 5, 4},
		{"monthly", "2026-11-30", "2027-01-01", 1, 0},
	}
	for _, tt := range tests {
		lastDone, _ := time.Parse(time.DateOnly, tt.lastDone)
		date, _ := time.Parse(time.DateOnly, tt.date)
		if got := StreakAfter(tt.frequency, streak, &lastDone, date); got != tt.after {
			t.Errorf("StreakAfter(%s, %s, %s) = %d, want %d", tt.frequency, tt.lastDone, tt.date, got, tt.after)
		}
		// Done when nothing is left to do in the period: the streak would not grow or restart
		if got, want := IsDone(tt.frequency, &lastDone, date), tt.after == streak; got != want {
			t.Errorf("IsDone(%s, %s, %s) = %v, want %v", tt.frequency, tt.lastDone, tt.date, got, want)
		}
		if got := CurrentStreak(tt.frequency, streak, &lastDone, date); got != tt.current {
			t.Errorf("CurrentStreak(%s, %s, %s) = %d, want %d", tt.frequency, tt.lastDone, tt.date, got, tt.current)
		}
	}
	if got := StreakAfter("daily", 0, nil, time.Now()); got != 1 {
		t.Errorf("first completion = %d, want 1", got)
	}
	if IsDone("daily", nil, time.Now()) {
		t.Error("a habit that was never done should not be done")
	}
}
