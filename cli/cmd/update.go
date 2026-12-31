//go:build !noupdate

// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package cmd

import (
	"errors"
	"os"
	"time"

	"github.com/ASPTechInc/Rhythmo/cli/config"
	"github.com/ASPTechInc/Rhythmo/cli/update"
	"github.com/spf13/cobra"
)

// programPath is a variable so that tests do not replace themselves.
var programPath = os.Executable

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Install the newest version",
	Long: `Install the newest version of the CLI from GitHub, after checking it against the
release's checksums.

Automatic updates are off by default. When they are on, Rhythmo asks GitHub for a
new version once a day, after a command has finished and installs it.`,
	Example: `  rhythmo update
  rhythmo update --check
  rhythmo update --auto on`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if auto, _ := cmd.Flags().GetString("auto"); cmd.Flags().Changed("auto") {
			if auto != "on" && auto != "off" {
				return errors.New("use --auto on or --auto off")
			}
			settings, err := update.LoadSettings()
			if err != nil {
				settings = update.Settings{} // Replace a damaged file
			}
			settings.Automatic = auto == "on"
			if err := settings.Save(); err != nil {
				return err
			}
			cmd.Printf("Automatic updates are %s\n", auto)
			return nil
		}
		if config.Version == config.Development {
			return errors.New("this copy was built from source; update it with git pull instead")
		}
		release, err := update.Latest()
		if err != nil {
			return err
		}
		checkOnly, _ := cmd.Flags().GetBool("check")
		switch {
		case !update.IsNewer(release.Tag, config.Version):
			cmd.Printf("You have the newest version (%s)\n", config.Version)
		case checkOnly:
			cmd.Printf("Version %s is available. Run 'rhythmo update' to install it.\n", release.Version())
		default:
			if err := install(release); err != nil {
				return err
			}
			cmd.Printf("Updated Rhythmo from %s to %s\n", config.Version, release.Version())
		}
		return nil
	},
}

func install(release update.Release) error {
	path, err := programPath()
	if err != nil {
		return err
	}
	return update.Install(release, path)
}

// updateAutomatically runs after every successful command. It writes to stderr,
// so that it never mixes with the output of a command such as export.
func updateAutomatically(cmd *cobra.Command) {
	settings, err := update.LoadSettings()
	if err != nil || cmd == updateCmd || !settings.Due(time.Now()) || config.Version == config.Development {
		return
	}
	settings.Checked = time.Now() // Also after a failure, so that being offline is not slow every time
	if settings.Save() != nil {
		return
	}
	release, err := update.Latest()
	if err == nil {
		if !update.IsNewer(release.Tag, config.Version) {
			return
		}
		err = install(release)
	}
	if err != nil {
		cmd.PrintErrf("Automatic update failed: %v\n", err)
		return
	}
	cmd.PrintErrf("Updated Rhythmo from %s to %s\n", config.Version, release.Version())
}

func init() {
	rootCmd.AddCommand(updateCmd)
	updateCmd.Flags().Bool("check", false, "only say whether there is a new version")
	updateCmd.Flags().String("auto", "", "turn automatic updates on or off")
	afterCommand = updateAutomatically
}
