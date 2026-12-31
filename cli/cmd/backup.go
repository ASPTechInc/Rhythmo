// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/ASPTechInc/Rhythmo/cli/model"
	"github.com/spf13/cobra"
)

var exportCmd = &cobra.Command{
	Use:   "export [file]",
	Short: "Save all habits to a backup file",
	Long: `Save all habits to a file that the CLI, web application and website can import.
It is encrypted with a password that you choose. Keep the password safe: without
it, nobody can open the backup. Without a file name, the backup is printed.

Scripts can give the password in RHYTHMO_BACKUP_PASSWORD.`,
	Example: `  rhythmo export habits.json
  rhythmo export habits.json --plain`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		plain, _ := cmd.Flags().GetBool("plain")
		var password string
		if !plain {
			var err error
			if password, err = newPassword(cmd); err != nil {
				return err
			}
		}
		habits, err := openStore().Habits()
		if err != nil {
			return err
		}
		data, err := json.MarshalIndent(model.NewBackup(habits), "", "  ")
		if err == nil && !plain {
			data, err = model.Encrypt(data, password)
		}
		if err != nil {
			return err
		}
		data = append(data, '\n')
		if len(args) == 0 {
			_, err = cmd.OutOrStdout().Write(data)
			return err
		}

		// Habits are personal, so only the current user can read the file. O_EXCL
		// refuses to replace a file that is already there.
		file, err := os.OpenFile(args[0], os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("%s already exists; choose another name", args[0])
		} else if err != nil {
			return err
		}
		if _, err = file.Write(data); err != nil {
			file.Close()
			return err
		}
		if err = file.Close(); err != nil {
			return err
		}
		protection := "encrypted"
		if plain {
			protection = "not encrypted"
		}
		cmd.Printf("Exported %s to %s (%s)\n", countText(len(habits)), args[0], protection)
		return nil
	},
}

var importCmd = &cobra.Command{
	Use:   "import <file>",
	Short: "Add the habits from a backup file",
	Long: `Add the habits from a file exported by the CLI, web application or website.
Habits whose name you already have are skipped, so nothing is overwritten.
You are asked for the password if the file is encrypted.`,
	Example: `  rhythmo import habits.json`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		data, err := os.ReadFile(args[0])
		if err != nil {
			return err
		}
		if model.IsEncrypted(data) {
			password, err := existingPassword(cmd)
			if err != nil {
				return err
			}
			if data, err = model.Decrypt(data, password); err != nil {
				return err
			}
		}
		backup, err := model.ParseBackup(data)
		if err != nil {
			return err
		}
		result, err := openStore().Import(backup)
		if err != nil {
			return err
		}
		cmd.Printf("Imported %s, skipped %d you already have\n", countText(result.Imported), result.Skipped)
		return nil
	},
}

// countText returns, for example, "1 habit" or "3 habits".
func countText(number int) string {
	if number == 1 {
		return "1 habit"
	}
	return fmt.Sprintf("%d habits", number)
}

func init() {
	rootCmd.AddCommand(exportCmd, importCmd)
	exportCmd.Flags().Bool("plain", false, "do not encrypt the backup")
}
