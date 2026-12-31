//go:build !noupdate

// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package cmd

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ASPTechInc/Rhythmo/cli/config"
	"github.com/ASPTechInc/Rhythmo/cli/model"
	"github.com/ASPTechInc/Rhythmo/cli/update"
)

// setUpUpdate offers version 2.0.0 to a CLI at version 1.0.0. It returns the
// path of the program and a function that counts the requests to GitHub.
func setUpUpdate(t *testing.T) (string, func() int) {
	t.Helper()
	folder := t.TempDir()
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(name, folder)
	}
	path := filepath.Join(folder, "rhythmo-cli")
	if err := os.WriteFile(path, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}

	requests := 0
	name := fmt.Sprintf("rhythmo-cli-v2.0.0-%s-%s", runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		switch base := "http://" + r.Host; r.URL.Path {
		case "/latest":
			fmt.Fprintf(w, `{"tag_name":"v2.0.0","assets":[{"name":%q,"browser_download_url":"%s/program"},{"name":"SHA256SUMS","browser_download_url":"%s/sums"}]}`, name, base, base)
		case "/program":
			fmt.Fprint(w, "new")
		case "/sums":
			fmt.Fprintf(w, "%x  %s\n", sha256.Sum256([]byte("new")), name)
		}
	}))
	address, version, program := update.Address, config.Version, programPath
	update.Address, config.Version = server.URL+"/latest", "1.0.0"
	programPath = func() (string, error) { return path, nil }
	t.Cleanup(func() {
		update.Address, config.Version, programPath = address, version, program
		server.Close()
	})
	return path, func() int { return requests }
}

func contents(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestUpdate(t *testing.T) {
	path, _ := setUpUpdate(t)
	if out, err := run(t, &fakeStore{}, "update", "--check"); err != nil || !strings.Contains(out, "2.0.0 is available") || contents(t, path) != "old" {
		t.Errorf("--check printed %q, %v", out, err)
	}
	if out, err := run(t, &fakeStore{}, "update"); err != nil || !strings.Contains(out, "from 1.0.0 to 2.0.0") || contents(t, path) != "new" {
		t.Errorf("update printed %q, %v", out, err)
	}
	config.Version = "2.0.0"
	if out, err := run(t, &fakeStore{}, "update"); err != nil || !strings.Contains(out, "newest version") {
		t.Errorf("printed %q, %v", out, err)
	}
	config.Version = config.Development
	if _, err := run(t, &fakeStore{}, "update"); err == nil {
		t.Error("a development copy should not replace itself")
	}
}

func TestAutomaticUpdate(t *testing.T) {
	path, requests := setUpUpdate(t)
	s := &fakeStore{habits: []model.Habit{{ID: 1, Name: "Read"}}}

	if _, err := run(t, s, "list"); err != nil || requests() != 0 {
		t.Fatalf("contacted GitHub %d times while automatic updates are off, %v", requests(), err)
	}
	if _, err := run(t, s, "update", "--auto", "maybe"); err == nil {
		t.Error("--auto maybe should be refused")
	}
	if _, err := run(t, s, "update", "--auto", "on"); err != nil || requests() != 0 {
		t.Fatalf("turning it on: %d requests, %v", requests(), err)
	}
	if out, err := run(t, s, "list"); err != nil || !strings.Contains(out, "Read") || !strings.Contains(out, "Updated Rhythmo") || contents(t, path) != "new" {
		t.Errorf("printed %q, %v", out, err)
	}
	before := requests()
	if _, err := run(t, s, "list"); err != nil || requests() != before {
		t.Error("it should check only once a day")
	}
	if _, err := run(t, s, "update", "--auto", "off"); err != nil {
		t.Error(err)
	}
}

func TestFailedAutomaticUpdateDoesNotFailTheCommand(t *testing.T) {
	path, _ := setUpUpdate(t)
	update.Address = "http://127.0.0.1:1"
	if err := (update.Settings{Automatic: true}).Save(); err != nil {
		t.Fatal(err)
	}
	if out, err := run(t, &fakeStore{}, "list"); err != nil || !strings.Contains(out, "Automatic update failed") || contents(t, path) != "old" {
		t.Errorf("printed %q, %v", out, err)
	}
}
