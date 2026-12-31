// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package config

import (
	"os"

	"github.com/joho/godotenv"
)

// LoadEnv reads .env from the current folder, then from the one above it, so
// the CLI finds the project's settings from the root and from cli/. Variables
// that are already set are not changed.
func LoadEnv() {
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")
}

// GetEnv returns an environment variable or fallback when it is empty.
func GetEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
