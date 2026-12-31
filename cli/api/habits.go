// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

// Package api calls the Rhythmo REST API.
package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ASPTechInc/Rhythmo/cli/model"
)

var client = &http.Client{Timeout: 15 * time.Second}

// Client manages habits through the web application at BaseURL, e.g. http://localhost:8080.
type Client struct {
	BaseURL string
}

// request sends in as JSON (unless nil) and decodes the answer into out (unless nil).
func (c Client) request(method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, strings.TrimRight(c.BaseURL, "/")+"/api/habits"+path, body)
	if err != nil {
		return err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach the web application (leave API_URL empty to use the database directly): %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		// The web application explains what went wrong in 'detail'. Another server may not.
		var problem struct {
			Detail string `json:"detail"`
		}
		if json.NewDecoder(resp.Body).Decode(&problem) == nil && problem.Detail != "" {
			return fmt.Errorf("%s", problem.Detail)
		}
		return fmt.Errorf("the web application answered %s", resp.Status)
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("could not read the web application's answer: %w", err)
	}
	return nil
}

// Habits returns all habits.
func (c Client) Habits() ([]model.Habit, error) {
	var habits []model.Habit
	err := c.request(http.MethodGet, "", nil, &habits)
	return habits, err
}

// Add creates a habit and returns it with its ID.
func (c Client) Add(habit model.Habit) (model.Habit, error) {
	var created model.Habit
	err := c.request(http.MethodPost, "", habit, &created)
	return created, err
}

// Update changes the given fields, named as in the API and returns the habit.
func (c Client) Update(id int, changes map[string]string) (model.Habit, error) {
	var habit model.Habit
	err := c.request(http.MethodPut, fmt.Sprintf("/%d", id), changes, &habit)
	return habit, err
}

// Import adds the habits in a backup, skipping names that already exist.
func (c Client) Import(backup model.Backup) (model.ImportResult, error) {
	var result model.ImportResult
	err := c.request(http.MethodPost, "/import", backup, &result)
	return result, err
}

// MarkDone records that a habit was done on a date.
func (c Client) MarkDone(id int, date time.Time) (model.Habit, error) {
	var habit model.Habit
	query := url.Values{"date": {date.Format(time.DateOnly)}}
	err := c.request(http.MethodPut, fmt.Sprintf("/%d/done?%s", id, query.Encode()), nil, &habit)
	return habit, err
}

// Delete removes a habit.
func (c Client) Delete(id int) error {
	return c.request(http.MethodDelete, fmt.Sprintf("/%d", id), nil, nil)
}
