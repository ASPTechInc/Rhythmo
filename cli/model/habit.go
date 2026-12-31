// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package model

import (
	"errors"

	"github.com/go-playground/validator/v10"
)

// problems explains what is wrong with a field that fails validation.
var problems = map[string]string{
	"Name":      "the name is required and can have up to 100 characters",
	"Category":  "the category can have up to 100 characters",
	"Status":    "the status must be active, paused, completed or abandoned",
	"Frequency": "the frequency must be daily, weekly or monthly",
	"Reminder":  "the reminder must be a time such as 09:00",
}

// Habit is a habit as the REST API sends and receives it. Dates are written as
// YYYY-MM-DD and the reminder as HH:MM or HH:MM:SS.
type Habit struct {
	ID          int    `json:"id,omitempty"`
	Name        string `json:"name" validate:"required,max=100"`
	Description string `json:"description,omitempty"`
	Category    string `json:"category,omitempty" validate:"max=100"`
	Status      string `json:"status,omitempty" validate:"omitempty,oneof=active paused completed abandoned"`
	Priority    string `json:"priority,omitempty"`
	Frequency   string `json:"frequency,omitempty" validate:"omitempty,oneof=daily weekly monthly"`
	Reminder    string `json:"reminder,omitempty" validate:"omitempty,datetime=15:04|datetime=15:04:05"`
	Streak      int    `json:"streak,omitempty" validate:"gte=0"`
	Done        bool   `json:"done,omitempty"` // Done in the current day, week or month
	StartDate   string `json:"startDate,omitempty" validate:"omitempty,datetime=2006-01-02"`
	EndDate     string `json:"endDate,omitempty" validate:"omitempty,datetime=2006-01-02"`
	LastDone    string `json:"lastDone,omitempty" validate:"omitempty,datetime=2006-01-02"`
}

// Validate checks the values before a habit is saved.
func (h *Habit) Validate() error {
	err := validator.New().Struct(h)
	var fields validator.ValidationErrors
	if errors.As(err, &fields) {
		if problem, ok := problems[fields[0].Field()]; ok {
			return errors.New(problem)
		}
	}
	return err
}
