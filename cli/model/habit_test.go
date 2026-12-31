// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package model

import "testing"

func TestValidate(t *testing.T) {
	valid := Habit{Name: "Read", Frequency: "weekly", Reminder: "09:00", Status: "active"}
	if err := valid.Validate(); err != nil {
		t.Errorf("valid habit: %v", err)
	}
	for field, habit := range map[string]Habit{
		"Name":      {},
		"Frequency": {Name: "Read", Frequency: "hourly"},
		"Status":    {Name: "Read", Status: "done"},
		"Reminder":  {Name: "Read", Reminder: "9 AM"},
	} {
		if err := habit.Validate(); err == nil || err.Error() != problems[field] {
			t.Errorf("%s: got %v, want %q", field, err, problems[field])
		}
	}
}
