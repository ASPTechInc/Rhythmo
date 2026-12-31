// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package cmd

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// editCmd represents the edit command
var editCmd = &cobra.Command{
	Use:   "edit <id>",
	Short: "Change a habit",
	Long: `Change a habit. Only the options you give are changed.
Use an empty value, such as --category "", to remove a description, category or priority.`,
	Example: `  rhythmo edit 1 --name "Read two chapters"
  rhythmo edit 1 --status paused`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parseID(args[0])
		if err != nil {
			return err
		}

		// Collect only the options that were given, using the names in the REST API
		changes := map[string]string{}
		cmd.Flags().VisitAll(func(flag *pflag.Flag) {
			if !flag.Changed {
				return
			}
			value := strings.TrimSpace(flag.Value.String())
			switch flag.Name {
			case "api":
				return
			case "status", "frequency":
				value = strings.ToLower(value)
			case "end-date": // Called endDate in the API
				date, dateErr := parseDate(value)
				if dateErr != nil {
					err = dateErr
				}
				changes["endDate"] = date.Format(time.DateOnly)
				return
			}
			if value == "" && flag.Name != "description" && flag.Name != "category" && flag.Name != "priority" {
				err = fmt.Errorf("--%s cannot be empty", flag.Name)
			}
			changes[flag.Name] = value
		})
		if err != nil {
			return err
		}
		if len(changes) == 0 {
			return errors.New("nothing to change; run 'rhythmo edit --help' to see the options")
		}

		habit, err := openStore().Update(id, changes)
		if err != nil {
			return err
		}
		cmd.Printf("Updated [%d] %s\n", habit.ID, habit.Name)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(editCmd)

	editCmd.Flags().StringP("name", "n", "", "name of the habit")
	editCmd.Flags().StringP("frequency", "f", "", "how often: daily, weekly or monthly")
	editCmd.Flags().StringP("end-date", "e", "", "end date, DD-MM-YYYY")
	editCmd.Flags().StringP("description", "d", "", "description of the habit")
	editCmd.Flags().StringP("category", "c", "", "category, e.g. health (created if it does not exist)")
	editCmd.Flags().StringP("reminder", "r", "", "reminder time to store, HH:MM")
	editCmd.Flags().StringP("priority", "p", "", "priority: low, medium or high")
	editCmd.Flags().String("status", "", "status: active, paused, completed or abandoned")
}
