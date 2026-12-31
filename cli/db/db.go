// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

// Package db reads and writes habits in PostgreSQL directly, without the web application.
package db

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/ASPTechInc/Rhythmo/cli/config"
	"github.com/ASPTechInc/Rhythmo/cli/model"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

// Store manages habits in the database set by the DB_* environment variables.
type Store struct{}

// connect builds the address with net/url, so that any character works in the password.
func connect(ctx context.Context) (*pgx.Conn, error) {
	dsn := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(config.GetEnv("DB_USER", "rhythmo_user"), os.Getenv("DB_PASSWORD")),
		Host:   net.JoinHostPort(config.GetEnv("DB_HOST", "localhost"), config.GetEnv("DB_PORT", "5433")),
		Path:   config.GetEnv("DB_NAME", "rhythmo_db"),
	}
	conn, err := pgx.Connect(ctx, dsn.String())
	if err != nil {
		return nil, fmt.Errorf("could not connect to the database: %w", err)
	}
	return conn, nil
}

// inTransaction runs fn and saves its changes only if it succeeds.
func inTransaction(fn func(ctx context.Context, tx pgx.Tx) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	conn, err := connect(ctx)
	if err != nil {
		return err
	}
	defer conn.Close(context.Background())
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error { return fn(ctx, tx) })
}

// selectHabits turns missing values into empty text, so that they fit in model.Habit.
const selectHabits = `
	SELECT h.id, h.name, COALESCE(h.description, ''), COALESCE(c.name, ''), COALESCE(h.status::text, ''),
	       COALESCE(p.name, ''), h.frequency, COALESCE(h.reminder_time::text, ''), COALESCE(h.streak, 0),
	       h.startDate::text, COALESCE(h.endDate::text, ''), h.lastDone
	FROM habits h
	LEFT JOIN habit_categories c ON c.id = h.category_id
	LEFT JOIN priority p ON p.id = h.priority`

// scanHabit reads a row of selectHabits. The database holds the streak as of the last
// completion, so it is worked out again for today.
func scanHabit(row pgx.CollectableRow) (model.Habit, error) {
	var h model.Habit
	var lastDone *time.Time
	err := row.Scan(&h.ID, &h.Name, &h.Description, &h.Category, &h.Status, &h.Priority, &h.Frequency,
		&h.Reminder, &h.Streak, &h.StartDate, &h.EndDate, &lastDone)
	if lastDone != nil {
		h.LastDone = lastDone.Format(time.DateOnly)
	}
	h.Done = model.IsDone(h.Frequency, lastDone, time.Now())
	h.Streak = model.CurrentStreak(h.Frequency, h.Streak, lastDone, time.Now())
	return h, err
}

// getHabit returns one habit or an error that names the ID when there is none.
func getHabit(ctx context.Context, tx pgx.Tx, id int) (model.Habit, error) {
	rows, err := tx.Query(ctx, selectHabits+` WHERE h.id = $1`, id)
	if err != nil {
		return model.Habit{}, err
	}
	habit, err := pgx.CollectExactlyOneRow(rows, scanHabit)
	if errors.Is(err, pgx.ErrNoRows) {
		return habit, notFound(id)
	}
	return habit, err
}

func notFound(id int) error {
	return fmt.Errorf("no habit has the ID %d", id)
}

// Habits returns all habits.
func (Store) Habits() (habits []model.Habit, err error) {
	err = inTransaction(func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, selectHabits+` ORDER BY h.id`)
		if err != nil {
			return err
		}
		habits, err = pgx.CollectRows(rows, scanHabit)
		return err
	})
	return habits, err
}

// lookUp returns the IDs of a habit's category and priority or nil for those it
// does not have. A category that does not exist yet is created.
func lookUp(ctx context.Context, tx pgx.Tx, habit model.Habit) (categoryID, priorityID *int, err error) {
	if habit.Category != "" {
		err = tx.QueryRow(ctx, `SELECT id FROM habit_categories WHERE lower(name) = lower($1)`, habit.Category).Scan(&categoryID)
		if errors.Is(err, pgx.ErrNoRows) {
			err = tx.QueryRow(ctx, `INSERT INTO habit_categories (name) VALUES ($1) RETURNING id`, habit.Category).Scan(&categoryID)
		}
		if err != nil {
			return nil, nil, fmt.Errorf("could not save the category: %w", err)
		}
	}
	if habit.Priority != "" {
		err = tx.QueryRow(ctx, `SELECT id FROM priority WHERE lower(name) = lower($1)`, habit.Priority).Scan(&priorityID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, errors.New("the priority must be low, medium or high")
		} else if err != nil {
			return nil, nil, err
		}
	}
	if habit.EndDate != "" && habit.EndDate < habit.StartDate {
		return nil, nil, errors.New("the end date cannot be before the start date")
	}
	return categoryID, priorityID, nil
}

// insertHabit adds a habit and returns its ID. Add and Import both use it.
func insertHabit(ctx context.Context, tx pgx.Tx, habit model.Habit) (id int, err error) {
	if habit.StartDate == "" {
		habit.StartDate = time.Now().Format(time.DateOnly)
	}
	// Dates as YYYY-MM-DD text sort in order. One day is allowed for other time zones.
	if habit.LastDone > time.Now().AddDate(0, 0, 1).Format(time.DateOnly) {
		return 0, errors.New("the last completion cannot be in the future")
	}
	categoryID, priorityID, err := lookUp(ctx, tx, habit)
	if err != nil {
		return 0, err
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO habits (name, description, category_id, priority, status, frequency, reminder_time, streak, startDate, endDate, lastDone)
		VALUES ($1, NULLIF($2, ''), $3, $4, COALESCE(NULLIF($5, ''), 'active')::habit_status,
		        COALESCE(NULLIF($6, ''), 'daily'), NULLIF($7, '')::time, $8, $9::text::date, NULLIF($10, '')::date, NULLIF($11, '')::date)
		RETURNING id`,
		habit.Name, habit.Description, categoryID, priorityID, habit.Status, habit.Frequency,
		habit.Reminder, habit.Streak, habit.StartDate, habit.EndDate, habit.LastDone).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("could not add the habit: %w", err)
	}
	return id, nil
}

// Add creates a habit and returns it with its ID.
func (Store) Add(habit model.Habit) (created model.Habit, err error) {
	err = inTransaction(func(ctx context.Context, tx pgx.Tx) error {
		id, err := insertHabit(ctx, tx, habit)
		if err != nil {
			return err
		}
		created, err = getHabit(ctx, tx, id)
		return err
	})
	return created, err
}

// Import adds the habits in a backup, skipping names that already exist. If one
// cannot be added, none are.
func (Store) Import(backup model.Backup) (result model.ImportResult, err error) {
	err = inTransaction(func(ctx context.Context, tx pgx.Tx) error {
		for i, habit := range backup.Habits {
			habit.Name = strings.TrimSpace(habit.Name)
			var exists bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM habits WHERE lower(name) = lower($1))`, habit.Name).Scan(&exists); err != nil {
				return err
			}
			if exists {
				result.Skipped++
				continue
			}
			if _, err := insertHabit(ctx, tx, habit); err != nil {
				return fmt.Errorf("habit %d: %w", i+1, err)
			}
			result.Imported++
		}
		return nil
	})
	if err != nil {
		return model.ImportResult{}, err
	}
	return result, nil
}

// Update changes the given fields, named as in the REST API and returns the habit.
func (Store) Update(id int, changes map[string]string) (habit model.Habit, err error) {
	err = inTransaction(func(ctx context.Context, tx pgx.Tx) error {
		var err error
		if habit, err = getHabit(ctx, tx, id); err != nil {
			return err
		}
		// Copy the changes onto the current habit, then check and save all of it
		fields := map[string]*string{
			"name": &habit.Name, "description": &habit.Description, "category": &habit.Category,
			"priority": &habit.Priority, "status": &habit.Status, "frequency": &habit.Frequency,
			"reminder": &habit.Reminder, "endDate": &habit.EndDate,
		}
		for name, value := range changes {
			field, ok := fields[name]
			if !ok {
				return fmt.Errorf("%q cannot be changed", name)
			}
			*field = value
		}
		if err := habit.Validate(); err != nil {
			return err
		}
		categoryID, priorityID, err := lookUp(ctx, tx, habit)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			UPDATE habits
			SET name = $2, description = NULLIF($3, ''), category_id = $4, priority = $5, status = $6::text::habit_status,
			    frequency = $7, reminder_time = NULLIF($8, '')::time, endDate = NULLIF($9, '')::date, updated_at = now()
			WHERE id = $1`,
			id, habit.Name, habit.Description, categoryID, priorityID, habit.Status, habit.Frequency, habit.Reminder, habit.EndDate)
		if err != nil {
			return fmt.Errorf("could not change the habit: %w", err)
		}
		habit, err = getHabit(ctx, tx, id)
		return err
	})
	return habit, err
}

// MarkDone records that a habit was done on a date and updates its streak.
func (Store) MarkDone(id int, date time.Time) (habit model.Habit, err error) {
	err = inTransaction(func(ctx context.Context, tx pgx.Tx) error {
		var frequency string
		var streak int
		var lastDone *time.Time
		// FOR UPDATE makes a second 'done' at the same moment wait, so neither is lost
		err := tx.QueryRow(ctx, `SELECT frequency, COALESCE(streak, 0), lastDone FROM habits WHERE id = $1 FOR UPDATE`, id).
			Scan(&frequency, &streak, &lastDone)
		if errors.Is(err, pgx.ErrNoRows) {
			return notFound(id)
		} else if err != nil {
			return err
		}

		day := date.Format(time.DateOnly)
		if day > time.Now().Format(time.DateOnly) {
			return errors.New("a habit cannot be marked as done for a future date")
		}
		if lastDone != nil && day < lastDone.Format(time.DateOnly) {
			return fmt.Errorf("this habit was already marked as done on %s, so an earlier date cannot be added",
				lastDone.Format(time.DateOnly))
		}

		_, err = tx.Exec(ctx, `UPDATE habits SET lastDone = $1::text::date, streak = $2, updated_at = now() WHERE id = $3`,
			day, model.StreakAfter(frequency, streak, lastDone, date), id)
		if err != nil {
			return fmt.Errorf("could not mark the habit as done: %w", err)
		}
		habit, err = getHabit(ctx, tx, id)
		return err
	})
	return habit, err
}

// Delete removes a habit.
func (Store) Delete(id int) error {
	return inTransaction(func(ctx context.Context, tx pgx.Tx) error {
		result, err := tx.Exec(ctx, `DELETE FROM habits WHERE id = $1`, id)
		if err != nil {
			return fmt.Errorf("could not delete the habit: %w", err)
		}
		if result.RowsAffected() == 0 {
			return notFound(id)
		}
		return nil
	})
}

// AddUser adds a user with a hashed password. No command uses it yet.
func AddUser(username, email, password string) error {
	if password == "" {
		return errors.New("the password is empty")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("could not hash the password: %w", err)
	}
	return inTransaction(func(ctx context.Context, tx pgx.Tx) error {
		result, err := tx.Exec(ctx, `INSERT INTO users (username, email, password_hash) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
			username, email, string(hash))
		if err != nil {
			return fmt.Errorf("could not add the user: %w", err)
		}
		if result.RowsAffected() == 0 {
			return errors.New("the username or email address is already in use")
		}
		return nil
	})
}
