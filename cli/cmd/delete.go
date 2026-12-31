// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package cmd

import "github.com/spf13/cobra"

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:     "delete <id>",
	Short:   "Delete a habit",
	Long:    `Delete a habit. Run 'rhythmo list' to see the IDs. This cannot be undone.`,
	Example: `  rhythmo delete 1`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parseID(args[0])
		if err != nil {
			return err
		}
		if err := openStore().Delete(id); err != nil {
			return err
		}
		cmd.Printf("Deleted habit %d\n", id)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
