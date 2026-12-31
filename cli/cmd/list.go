// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package cmd

import "github.com/spf13/cobra"

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all habits",
	Long:  `List all habits. [x] means that the habit is done for the current day, week or month.`,
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		habits, err := openStore().Habits()
		if err != nil {
			return err
		}
		if len(habits) == 0 {
			cmd.Println("No habits found.")
		}
		for _, h := range habits {
			mark := "[ ]"
			if h.Done {
				mark = "[x]"
			}
			cmd.Printf("%s [%d] %s (Streak: %s)\n", mark, h.ID, h.Name, streakText(h))
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
