// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package config

// Development is the version of a copy that was not built by the release workflow.
const Development = "development"

// Version is set when building a release:
// go build -ldflags "-X github.com/ASPTechInc/Rhythmo/cli/config.Version=1.0.0"
var Version = Development
