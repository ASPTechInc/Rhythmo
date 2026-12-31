// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package main

import (
	"os"

	"github.com/ASPTechInc/Rhythmo/cli/cmd"
	"github.com/ASPTechInc/Rhythmo/cli/config"
)

func main() {
	config.LoadEnv() // Before the commands, which read API_URL and DB_*
	if err := cmd.Execute(); err != nil {
		os.Exit(1) // Cobra has already printed the error
	}
}
