// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package cmd

import (
	"strings"
	"time"

	"github.com/ASPTechInc/Rhythmo/cli/model"
	"github.com/spf13/cobra"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add <name>",
	Short: "Add a new habit",
	Long:  `Add a new habit to your list. Only the name is required.`,
	Example: `  rhythmo add "Read a book"
  rhythmo add "Exercise" --frequency weekly --category fitness --priority high \
    --description "Go for a run" --reminder 09:00 --start-date 01-10-2025`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// text reads an option without the spaces around it
		text := func(flag string) string {
			value, _ := cmd.Flags().GetString(flag)
			return strings.TrimSpace(value)
		}

		habit := model.Habit{
			Name:        strings.TrimSpace(args[0]),
			Description: text("description"),
			Category:    text("category"),
			Status:      strings.ToLower(text("status")),
			Priority:    text("priority"),
			Frequency:   strings.ToLower(text("frequency")),
			Reminder:    text("reminder"),
		}
		for flag, field := range map[string]*string{"start-date": &habit.StartDate, "end-date": &habit.EndDate} {
			if value := text(flag); value != "" {
				date, err := parseDate(value)
				if err != nil {
					return err
				}
				*field = date.Format(time.DateOnly)
			}
		}
		if err := habit.Validate(); err != nil {
			return err
		}

		created, err := openStore().Add(habit)
		if err != nil {
			return err
		}
		cmd.Printf("Added [%d] %s\n", created.ID, created.Name)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)

	addCmd.Flags().StringP("frequency", "f", "daily", "how often: daily, weekly or monthly")
	addCmd.Flags().StringP("start-date", "s", "", "start date, DD-MM-YYYY (default today)")
	addCmd.Flags().StringP("end-date", "e", "", "end date, DD-MM-YYYY")
	addCmd.Flags().StringP("description", "d", "", "description of the habit")
	addCmd.Flags().StringP("category", "c", "", "category, e.g. health (created if it does not exist)")
	addCmd.Flags().StringP("reminder", "r", "", "reminder time to store, HH:MM")
	addCmd.Flags().StringP("priority", "p", "", "priority: low, medium or high")
	addCmd.Flags().String("status", "active", "status: active, paused, completed or abandoned")
}
