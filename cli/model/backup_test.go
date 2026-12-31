// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package model

import (
	"encoding/json"
	"testing"
)

func TestBackupRoundTrip(t *testing.T) {
	data, err := json.Marshal(NewBackup([]Habit{{Name: "Read", Streak: 2, LastDone: "2026-12-29"}}))
	if err != nil {
		t.Fatal(err)
	}
	backup, err := ParseBackup(data)
	if err != nil || len(backup.Habits) != 1 || backup.Habits[0].LastDone != "2026-12-29" {
		t.Errorf("got %+v, %v", backup, err)
	}

	empty, _ := json.Marshal(NewBackup(nil))
	if _, err := ParseBackup(empty); err != nil {
		t.Errorf("an empty backup should be valid: %v", err)
	}
}

func TestParseBackupRefusesOtherFiles(t *testing.T) {
	for _, data := range []string{
		"", "[]", "{}", `{"version":2,"habits":[]}`, `{"version":1}`,
		`{"version":1,"habits":[{"name":""}]}`, `{"version":1,"habits":[{"name":"A","lastDone":"soon"}]}`,
	} {
		if _, err := ParseBackup([]byte(data)); err == nil {
			t.Errorf("%q should be refused", data)
		}
	}
}
