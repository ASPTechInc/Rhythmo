// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package cmd

import (
	"time"

	"github.com/spf13/cobra"
)

// doneCmd represents the done command
var doneCmd = &cobra.Command{
	Use:   "done <id>",
	Short: "Mark a habit as completed",
	Long: `Mark a habit as done and update its streak.
Without --date, today is used. Dates must not be before the last completion.`,
	Example: `  rhythmo done 1
  rhythmo done 1 --date 01-10-2025`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parseID(args[0])
		if err != nil {
			return err
		}
		date := time.Now()
		if text, _ := cmd.Flags().GetString("date"); text != "" {
			if date, err = parseDate(text); err != nil {
				return err
			}
		}

		habit, err := openStore().MarkDone(id, date)
		if err != nil {
			return err
		}
		cmd.Printf("%s done on %s (Streak: %s)\n", habit.Name, date.Format("02-01-2006"), streakText(habit))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(doneCmd)
	doneCmd.Flags().StringP("date", "d", "", "date the habit was done, DD-MM-YYYY (default today)")
}
