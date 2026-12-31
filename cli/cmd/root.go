// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

// Package cmd defines the commands of the Rhythmo CLI.
// Run it with: go run . <command>
package cmd

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/ASPTechInc/Rhythmo/cli/api"
	"github.com/ASPTechInc/Rhythmo/cli/config"
	"github.com/ASPTechInc/Rhythmo/cli/db"
	"github.com/ASPTechInc/Rhythmo/cli/model"
	"github.com/spf13/cobra"
)

// store is where habits are kept: the web application's REST API or the database.
type store interface {
	Habits() ([]model.Habit, error)
	Add(model.Habit) (model.Habit, error)
	MarkDone(id int, date time.Time) (model.Habit, error)
	Update(id int, changes map[string]string) (model.Habit, error)
	Import(model.Backup) (model.ImportResult, error)
	Delete(id int) error
}

var apiURL string

// afterCommand is set by update.go, unless the CLI is built with -tags noupdate.
var afterCommand func(*cobra.Command)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "rhythmo",
	Short: "Track your habits and build better routines",
	Long: `Rhythmo is a CLI tool to help track habits and build better routines.
You can add, list and manage your habits easily from the command line.

It uses the web application at API_URL or the database directly when API_URL is empty.`,
	SilenceUsage: true, // Do not print the help text when a command fails
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		if afterCommand != nil {
			afterCommand(cmd)
		}
	},
}

// Execute runs the command given on the command line.
func Execute() error {
	rootCmd.SetOut(os.Stdout) // cmd.Print writes to stderr by default
	rootCmd.Version = config.Version
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(&apiURL, "api", "", `web application address, e.g. http://localhost:8080 (default: API_URL)`)
}

// openStore is a variable so that tests can replace it.
var openStore = func() store {
	// --api wins over API_URL and --api "" chooses the database
	address := apiURL
	if !rootCmd.PersistentFlags().Changed("api") {
		address = os.Getenv("API_URL")
	}
	if address == "" {
		return db.Store{}
	}
	return api.Client{BaseURL: address}
}

func parseID(text string) (int, error) {
	id, err := strconv.Atoi(text)
	if err != nil || id < 1 {
		return 0, fmt.Errorf("%q is not a habit ID; run 'rhythmo list' to see the IDs", text)
	}
	return id, nil
}

// parseDate accepts DD-MM-YYYY and YYYY-MM-DD.
func parseDate(text string) (time.Time, error) {
	for _, layout := range []string{"02-01-2006", time.DateOnly} {
		if date, err := time.Parse(layout, text); err == nil {
			return date, nil
		}
	}
	return time.Time{}, fmt.Errorf("%q is not a valid date; use DD-MM-YYYY", text)
}

// streakText describes a streak, e.g. "1 day" or "3 weeks".
func streakText(h model.Habit) string {
	unit := map[string]string{"weekly": "week", "monthly": "month"}[h.Frequency]
	if unit == "" {
		unit = "day"
	}
	if h.Streak != 1 {
		unit += "s"
	}
	return fmt.Sprintf("%d %s", h.Streak, unit)
}
