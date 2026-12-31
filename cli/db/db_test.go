// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package db

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ASPTechInc/Rhythmo/cli/model"
	"github.com/jackc/pgx/v5"
)

// These tests need PostgreSQL with scripts/init.sql loaded: run ./scripts/test-db.sh.
// They delete every habit, so they only accept a database whose name ends in _test.
func setUp(t *testing.T) Store {
	t.Helper()
	if !strings.HasSuffix(os.Getenv("DB_NAME"), "_test") {
		t.Skip("DB_NAME does not end in _test; run ./scripts/test-db.sh")
	}
	err := inTransaction(func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM habits`)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return Store{}
}

func day(offset int) time.Time { return time.Now().AddDate(0, 0, offset) }

func TestHabitLifecycle(t *testing.T) {
	s := setUp(t)
	habit, err := s.Add(model.Habit{Name: "Read", Category: "learning", Priority: "HIGH", Reminder: "09:00"})
	if err != nil {
		t.Fatal(err)
	}
	if habit.Category != "Learning" || habit.Priority != "High" || habit.Frequency != "daily" ||
		habit.Status != "active" || habit.Reminder != "09:00:00" || habit.StartDate != day(0).Format(time.DateOnly) {
		t.Errorf("added %+v", habit)
	}

	if _, err = s.MarkDone(habit.ID, day(-1)); err != nil {
		t.Fatal(err)
	}
	habit, err = s.MarkDone(habit.ID, day(0))
	if err != nil || habit.Streak != 2 || !habit.Done {
		t.Errorf("done: %+v, %v", habit, err)
	}
	for _, offset := range []int{-3, 1} {
		if _, err := s.MarkDone(habit.ID, day(offset)); err == nil {
			t.Errorf("day %d should be refused", offset)
		}
	}

	habit, err = s.Update(habit.ID, map[string]string{"name": "Read more", "status": "paused", "priority": ""})
	if err != nil || habit.Name != "Read more" || habit.Status != "paused" || habit.Priority != "" ||
		habit.Category != "Learning" || habit.Streak != 2 {
		t.Errorf("updated %+v, %v", habit, err)
	}
	for _, changes := range []map[string]string{{"name": ""}, {"frequency": "hourly"}, {"priority": "urgent"}, {"id": "9"}} {
		if _, err := s.Update(habit.ID, changes); err == nil {
			t.Errorf("%v should be refused", changes)
		}
	}

	if err := s.Delete(habit.ID); err != nil {
		t.Fatal(err)
	}
	if habits, err := s.Habits(); err != nil || len(habits) != 0 {
		t.Errorf("after delete: %v, %v", habits, err)
	}
	if err := s.Delete(habit.ID); err == nil {
		t.Error("deleting a missing habit should fail")
	}
}

func TestImport(t *testing.T) {
	s := setUp(t)
	if _, err := s.Add(model.Habit{Name: "Read"}); err != nil {
		t.Fatal(err)
	}
	today := day(0).Format(time.DateOnly)
	backup := model.NewBackup([]model.Habit{
		{Name: "READ"},
		{Name: "Run", Category: "Brand new", Streak: 5, LastDone: today},
	})
	for i, want := range []model.ImportResult{{Imported: 1, Skipped: 1}, {Skipped: 2}} {
		if got, err := s.Import(backup); err != nil || got != want {
			t.Errorf("import %d = %+v, %v; want %+v", i+1, got, err, want)
		}
	}
	habits, err := s.Habits()
	if err != nil || len(habits) != 2 || habits[1].Streak != 5 || habits[1].LastDone != today || habits[1].Category != "Brand new" {
		t.Errorf("habits = %+v, %v", habits, err)
	}

	// One bad habit undoes the whole import
	if _, err := s.Import(model.NewBackup([]model.Habit{{Name: "Good"}, {Name: "Bad", Priority: "urgent"}})); err == nil {
		t.Error("an unknown priority should be refused")
	}
	if habits, _ := s.Habits(); len(habits) != 2 {
		t.Errorf("a failed import left %d habits, want 2", len(habits))
	}
}

func TestInputIsNotRunAsSQL(t *testing.T) {
	s := setUp(t)
	name := `'); DELETE FROM habits; --`
	if habit, err := s.Add(model.Habit{Name: name, Category: name}); err != nil || habit.Name != name {
		t.Errorf("got %+v, %v", habit, err)
	}
}

func TestAddUserHashesPassword(t *testing.T) {
	setUp(t)
	username := "test-" + time.Now().Format("150405.000000")
	if err := AddUser(username, username+"@example.com", "secret"); err != nil {
		t.Fatal(err)
	}
	if err := AddUser(username, "other@example.com", "secret"); err == nil {
		t.Error("a repeated username should be refused")
	}
	_ = inTransaction(func(ctx context.Context, tx pgx.Tx) error {
		var hash string
		if err := tx.QueryRow(ctx, `DELETE FROM users WHERE username = $1 RETURNING password_hash`, username).Scan(&hash); err != nil {
			t.Error(err)
		}
		if !strings.HasPrefix(hash, "$2") {
			t.Error("the password is not stored as a bcrypt hash")
		}
		return nil
	})
}

func TestInvalidHabitsAreRefused(t *testing.T) {
	s := setUp(t)
	for _, habit := range []model.Habit{
		{Name: "A", Priority: "urgent"},
		{Name: "A", StartDate: "2026-01-02", EndDate: "2026-01-01"},
		{Name: "A", LastDone: "2999-01-01"},
		{Name: strings.Repeat("A", 101)},
	} {
		if _, err := s.Add(habit); err == nil {
			t.Errorf("%+v should be refused", habit)
		}
	}
	if habits, err := s.Habits(); err != nil || len(habits) != 0 {
		t.Errorf("habits = %v, %v", habits, err)
	}
	if _, err := s.Update(999999, map[string]string{"name": "A"}); err == nil || !strings.Contains(err.Error(), "no habit") {
		t.Errorf("Update() = %v", err)
	}
	if _, err := s.MarkDone(999999, day(0)); err == nil || !strings.Contains(err.Error(), "no habit") {
		t.Errorf("MarkDone() = %v", err)
	}
}

func TestMissedDaysEndAStreak(t *testing.T) {
	s := setUp(t)
	habit, err := s.Add(model.Habit{Name: "Read", Streak: 5, LastDone: day(-3).Format(time.DateOnly)})
	if err != nil || habit.Streak != 0 || habit.Done {
		t.Errorf("after three days: %+v, %v", habit, err)
	}
	if habit, err = s.MarkDone(habit.ID, day(0)); err != nil || habit.Streak != 1 {
		t.Errorf("done again: %+v, %v", habit, err)
	}
}

// These two do not need PostgreSQL.

func TestDatabaseThatIsNotRunning(t *testing.T) {
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "1")
	t.Setenv("DB_PASSWORD", "private-password")
	_, err := Store{}.Habits()
	if err == nil || !strings.Contains(err.Error(), "could not connect") {
		t.Errorf("got %v", err)
	}
	if err != nil && strings.Contains(err.Error(), "private-password") {
		t.Error("the error shows the password")
	}
}

func TestUserNeedsAPassword(t *testing.T) {
	if err := AddUser("someone", "someone@example.com", ""); err == nil {
		t.Error("an empty password should be refused")
	}
}
