// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// BackupVersion is the version of the backup format, described in docs/md/backup-format.md.
const BackupVersion = 1

// Backup is the file that the CLI, web application and website export.
type Backup struct {
	App        string    `json:"app"`
	Version    int       `json:"version"`
	ExportedAt time.Time `json:"exportedAt"`
	Habits     []Habit   `json:"habits"`
}

// NewBackup returns a backup of the given habits.
func NewBackup(habits []Habit) Backup {
	if habits == nil {
		habits = []Habit{} // Written as [] instead of null
	}
	return Backup{App: "rhythmo", Version: BackupVersion, ExportedAt: time.Now().UTC().Truncate(time.Second), Habits: habits}
}

// ParseBackup reads a backup file and checks its habits.
func ParseBackup(data []byte) (Backup, error) {
	var backup Backup
	if err := json.Unmarshal(data, &backup); err != nil {
		return backup, fmt.Errorf("this is not a Rhythmo backup file: %w", err)
	}
	if backup.Version != BackupVersion || backup.Habits == nil {
		return backup, errors.New("this is not a Rhythmo backup file or it is from a newer version")
	}
	for i := range backup.Habits {
		if err := backup.Habits[i].Validate(); err != nil {
			return backup, fmt.Errorf("habit %d: %w", i+1, err)
		}
	}
	return backup, nil
}

// ImportResult counts the habits an import added and those it skipped because
// their name already exists.
type ImportResult struct {
	Imported int `json:"imported"`
	Skipped  int `json:"skipped"`
}
