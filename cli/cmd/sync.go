// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package cmd

import "github.com/spf13/cobra"

// syncCmd represents the sync command
var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Check the connection to your habits",
	Long: `Check that the CLI can reach your habits.
The CLI keeps no separate copy: every command reads and changes the same
habits as the web application, so there is nothing to copy between them.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		habits, err := openStore().Habits()
		if err != nil {
			return err
		}
		cmd.Printf("Connected. The CLI and web application share the same habits (%d), so they are always in sync.\n", len(habits))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
}
