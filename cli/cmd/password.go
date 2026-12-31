// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package cmd

import (
	"errors"
	"fmt"
	"os"
	"unicode/utf8"

	"github.com/ASPTechInc/Rhythmo/cli/model"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// passwordVariable lets a script give the password. There is no option for it,
// because other users can see the options of a running program.
const passwordVariable = "RHYTHMO_BACKUP_PASSWORD"

// readPassword asks for a password without showing it. Tests replace it.
var readPassword = func(cmd *cobra.Command, question string) (string, error) {
	input := int(os.Stdin.Fd())
	if !term.IsTerminal(input) {
		return "", fmt.Errorf("a password is needed; set %s", passwordVariable)
	}
	cmd.PrintErr(question) // Not to stdout, which may hold the backup
	password, err := term.ReadPassword(input)
	cmd.PrintErrln()
	return string(password), err
}

// newPassword asks twice, because a typing mistake would lock the backup for good.
func newPassword(cmd *cobra.Command) (string, error) {
	password := os.Getenv(passwordVariable)
	if password == "" {
		var err error
		if password, err = readPassword(cmd, "Choose a password for the backup: "); err != nil {
			return "", fmt.Errorf("%w or use --plain to export without encryption", err)
		}
		repeated, err := readPassword(cmd, "Repeat the password: ")
		if err != nil {
			return "", err
		}
		if password != repeated {
			return "", errors.New("the passwords are not the same")
		}
	}
	if utf8.RuneCountInString(password) < model.MinPassword {
		return "", fmt.Errorf("the password needs at least %d characters; use --plain to export without encryption", model.MinPassword)
	}
	return password, nil
}

func existingPassword(cmd *cobra.Command) (string, error) {
	if password := os.Getenv(passwordVariable); password != "" {
		return password, nil
	}
	return readPassword(cmd, "Password of the backup: ")
}
