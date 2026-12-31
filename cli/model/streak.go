// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package model

import (
	"strings"
	"time"
)

// A streak counts consecutive days, weeks (from Monday) or months in which a
// habit was done, depending on its frequency. Streaks.java in the web application has
// the same rules, so change both.

// period numbers the day, week or month that a date falls in.
func period(frequency string, date time.Time) int {
	// Days since 1970-01-01, using only the date so that the time zone does not matter
	day := int(time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400)
	switch strings.ToLower(frequency) {
	case "weekly":
		return (day + 3) / 7 // 1970-01-01 was a Thursday
	case "monthly":
		return date.Year()*12 + int(date.Month())
	default:
		return day
	}
}

// StreakAfter returns the streak once a habit is done on the given date.
func StreakAfter(frequency string, streak int, lastDone *time.Time, date time.Time) int {
	if lastDone == nil {
		return 1
	}
	switch period(frequency, date) - period(frequency, *lastDone) {
	case 0: // Doing it twice in one period counts once
		return max(streak, 1)
	case 1:
		return streak + 1
	default: // A longer gap starts a new streak
		return 1
	}
}

// CurrentStreak returns the streak as of today: 0 once a whole period is missed.
// It is kept while the current period can still be completed.
func CurrentStreak(frequency string, streak int, lastDone *time.Time, today time.Time) int {
	if lastDone == nil || period(frequency, today)-period(frequency, *lastDone) > 1 {
		return 0
	}
	return streak
}

// IsDone reports whether a habit has been done in the current period.
func IsDone(frequency string, lastDone *time.Time, today time.Time) bool {
	return lastDone != nil && period(frequency, *lastDone) >= period(frequency, today)
}
