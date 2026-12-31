// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEnv(t *testing.T) {
	// Values are taken from the folder above, but never replace ones already set
	root := t.TempDir()
	child := filepath.Join(root, "cli")
	if err := os.Mkdir(child, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte("RHYTHMO_A=file\nRHYTHMO_B=file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(child)
	t.Setenv("RHYTHMO_A", "set")
	t.Setenv("RHYTHMO_B", "")
	os.Unsetenv("RHYTHMO_B")

	LoadEnv()
	if a, b := os.Getenv("RHYTHMO_A"), os.Getenv("RHYTHMO_B"); a != "set" || b != "file" {
		t.Errorf("A = %q, B = %q", a, b)
	}
	if got := GetEnv("RHYTHMO_MISSING", "default"); got != "default" {
		t.Errorf("fallback = %q", got)
	}
}
