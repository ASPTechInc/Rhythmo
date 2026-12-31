//go:build !noupdate

// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

// Package update installs new releases of the CLI from GitHub. Building with
// -tags noupdate leaves it out, for application stores and Linux distributions that
// install updates themselves.
package update

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Address is where the newest release is described. Tests replace it.
var Address = "https://api.github.com/repos/ASPTechInc/Rhythmo/releases/latest"

const (
	maxSize   = 200 << 20 // The largest file to download, in bytes
	checksums = "SHA256SUMS"
)

var client = &http.Client{Timeout: 2 * time.Minute}

// Release is a published version of Rhythmo.
type Release struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

// Version returns the version without the leading v.
func (r Release) Version() string { return strings.TrimPrefix(r.Tag, "v") }

func get(address string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "rhythmo-cli")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub answered %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSize+1))
	if err == nil && len(data) > maxSize {
		err = errors.New("the file is too large")
	}
	return data, err
}

// Latest returns the newest release.
func Latest() (Release, error) {
	var release Release
	data, err := get(Address)
	if err == nil {
		err = json.Unmarshal(data, &release)
	}
	if err == nil && release.Tag == "" {
		err = errors.New("GitHub did not name a release")
	}
	if err != nil {
		return release, fmt.Errorf("could not check for updates: %w", err)
	}
	return release, nil
}

var versionPattern = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)(-.+)?$`)

// IsNewer reports whether latest is a newer version than current. It is false
// for versions that are not numbers, such as development builds.
func IsNewer(latest, current string) bool {
	a, b := versionPattern.FindStringSubmatch(latest), versionPattern.FindStringSubmatch(current)
	if a == nil || b == nil {
		return false
	}
	for i := 1; i <= 3; i++ {
		x, _ := strconv.Atoi(a[i])
		y, _ := strconv.Atoi(b[i])
		if x != y {
			return x > y
		}
	}
	return a[4] == "" && b[4] != "" // 1.0.0 is newer than 1.0.0-beta.1
}

func (r Release) download(name string) ([]byte, error) {
	for _, asset := range r.Assets {
		if asset.Name == name {
			data, err := get(asset.URL)
			if err != nil {
				return nil, fmt.Errorf("could not download %s: %w", name, err)
			}
			return data, nil
		}
	}
	return nil, fmt.Errorf("release %s has no file called %s", r.Tag, name)
}

// Install downloads a release for this computer, checks it against the
// release's checksums and puts it in place of the program at path.
func Install(release Release, path string) error {
	name := fmt.Sprintf("rhythmo-cli-%s-%s-%s", release.Tag, runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	sums, err := release.download(checksums)
	if err != nil {
		return err
	}
	program, err := release.download(name)
	if err != nil {
		return err
	}
	hash := sha256.Sum256(program)
	want := hex.EncodeToString(hash[:]) + "  " + name
	found := false
	for line := range bytes.Lines(sums) {
		found = found || strings.TrimSpace(string(line)) == want
	}
	if !found {
		return fmt.Errorf("%s does not match its checksum, so it was not installed", name)
	}
	return replace(path, program)
}

// replace writes the new program next to the old one first, so that a failure
// half-way leaves the old one working.
func replace(path string, program []byte) error {
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".rhythmo-update-*")
	if err != nil {
		return fmt.Errorf("cannot write to the folder that Rhythmo is in: %w", err)
	}
	defer os.Remove(file.Name()) // Does nothing once it has been renamed
	_, err = file.Write(program)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Chmod(file.Name(), 0o755)
	}
	if err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		// Windows does not let a running program be replaced, but it can be renamed
		_ = os.Remove(path + ".old")
		if err := os.Rename(path, path+".old"); err != nil {
			return err
		}
		if err := os.Rename(file.Name(), path); err != nil {
			_ = os.Rename(path+".old", path)
			return err
		}
		return nil
	}
	return os.Rename(file.Name(), path)
}
