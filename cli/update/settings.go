//go:build !noupdate

// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package update

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Settings are kept in the user's configuration folder, e.g. ~/.config/rhythmo.
type Settings struct {
	Automatic bool      `json:"automatic"`
	Checked   time.Time `json:"checked"`
}

// Due reports whether it is time for an automatic check, which happens once a day.
func (s Settings) Due(now time.Time) bool {
	return s.Automatic && now.Sub(s.Checked) >= 24*time.Hour
}

func settingsFile() (string, error) {
	folder, err := os.UserConfigDir()
	return filepath.Join(folder, "rhythmo", "updates.json"), err
}

// LoadSettings returns the saved settings. Automatic updates are off by default.
func LoadSettings() (Settings, error) {
	var settings Settings
	path, err := settingsFile()
	if err != nil {
		return settings, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return settings, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &settings)
	}
	return settings, err
}

// Save stores the settings.
func (s Settings) Save() error {
	path, err := settingsFile()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}
