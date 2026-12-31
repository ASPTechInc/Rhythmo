//go:build !noupdate

// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package update

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestIsNewer(t *testing.T) {
	for _, tt := range []struct {
		latest, current string
		want            bool
	}{
		{"v1.2.0", "1.1.9", true}, {"v1.10.0", "1.9.0", true}, {"v1.0.0", "1.0.0", false},
		{"v1.0.0", "1.1.0", false}, {"v1.0.0", "1.0.0-beta.1", true}, {"v1.0.0-beta.1", "1.0.0", false},
		{"v1.0.0", "development", false}, {"nightly", "1.0.0", false},
	} {
		if got := IsNewer(tt.latest, tt.current); got != tt.want {
			t.Errorf("IsNewer(%s, %s) = %v", tt.latest, tt.current, got)
		}
	}
}

// fakeGitHub serves a release whose checksum file has the given sum.
func fakeGitHub(t *testing.T, program, sum string) {
	t.Helper()
	name := fmt.Sprintf("rhythmo-cli-v2.0.0-%s-%s", runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	mux.HandleFunc("/latest", func(w http.ResponseWriter, r *http.Request) {
		asset := func(name string) map[string]string {
			return map[string]string{"name": name, "browser_download_url": server.URL + "/" + name}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"tag_name": "v2.0.0", "assets": []any{asset(name), asset(checksums)}})
	})
	mux.HandleFunc("/"+name, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, program) })
	mux.HandleFunc("/"+checksums, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%064d  other-file\n%s  %s\n", 0, sum, name)
	})
	original := Address
	Address = server.URL + "/latest"
	t.Cleanup(func() {
		Address = original
		server.Close()
	})
}

func TestInstall(t *testing.T) {
	const program = "new program"
	right := fmt.Sprintf("%x", sha256.Sum256([]byte(program)))
	for sum, want := range map[string]string{right: program, strings.Repeat("0", 64): "old program"} {
		fakeGitHub(t, program, sum)
		path := filepath.Join(t.TempDir(), "rhythmo-cli")
		if err := os.WriteFile(path, []byte("old program"), 0o755); err != nil {
			t.Fatal(err)
		}
		release, err := Latest()
		if err != nil || release.Version() != "2.0.0" {
			t.Fatalf("Latest() = %+v, %v", release, err)
		}
		err = Install(release, path)
		if (err == nil) != (sum == right) {
			t.Errorf("Install() = %v", err)
		}
		if data, _ := os.ReadFile(path); string(data) != want {
			t.Errorf("the program is now %q, want %q", data, want)
		}
		if info, _ := os.Stat(path); runtime.GOOS != "windows" && info.Mode().Perm() != 0o755 {
			t.Errorf("mode = %v", info.Mode())
		}
		if files, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".rhythmo-update-*")); len(files) != 0 {
			t.Errorf("left behind %v", files)
		}
	}
}

func TestInstallNeedsAFileForThisComputer(t *testing.T) {
	if err := Install(Release{Tag: "v2.0.0"}, "unused"); err == nil {
		t.Error("a release without files should be refused")
	}
}

func TestLatestReportsProblems(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/empty" {
			fmt.Fprint(w, "{}")
			return
		}
		http.Error(w, "rate limit", http.StatusForbidden)
	}))
	defer server.Close()
	original := Address
	defer func() { Address = original }()
	for _, path := range []string{"/empty", "/limit"} {
		Address = server.URL + path
		if _, err := Latest(); err == nil {
			t.Errorf("%s should fail", path)
		}
	}
}

func TestSettings(t *testing.T) {
	folder := t.TempDir()
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(name, folder)
	}
	now := time.Now()
	settings, err := LoadSettings()
	if err != nil || settings.Automatic || settings.Due(now) {
		t.Errorf("automatic updates should be off by default: %+v, %v", settings, err)
	}
	if err := (Settings{Automatic: true, Checked: now}).Save(); err != nil {
		t.Fatal(err)
	}
	settings, err = LoadSettings()
	if err != nil || !settings.Automatic || settings.Due(now.Add(time.Hour)) || !settings.Due(now.Add(25*time.Hour)) {
		t.Errorf("got %+v, %v", settings, err)
	}
}

func TestProblemsLeaveTheProgramWorking(t *testing.T) {
	fakeGitHub(t, "new program", fmt.Sprintf("%x", sha256.Sum256([]byte("new program"))))
	release, err := Latest()
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	if err := Install(release, filepath.Join(folder, "missing")); err == nil {
		t.Error("a program that does not exist cannot be replaced")
	}

	// A folder such as /usr/bin, which needs an administrator
	path := filepath.Join(folder, "rhythmo-cli")
	if err := os.WriteFile(path, []byte("old program"), 0o755); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		_ = os.Chmod(folder, 0o500)
		defer os.Chmod(folder, 0o700)
		if err := Install(release, path); err == nil || !strings.Contains(err.Error(), "cannot write") {
			t.Errorf("got %v", err)
		}
	}

	for i := range release.Assets { // The files were removed from the release
		release.Assets[i].URL += "-missing"
	}
	if err := Install(release, path); err == nil || !strings.Contains(err.Error(), "could not download") {
		t.Errorf("got %v", err)
	}
	if data, _ := os.ReadFile(path); string(data) != "old program" {
		t.Errorf("the program is now %q", data)
	}
}

func TestSettingsThatCannotBeUsed(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(name, file) // A file where the folder should be
	}
	if err := (Settings{}).Save(); err == nil {
		t.Error("settings cannot be saved inside a file")
	}
}
