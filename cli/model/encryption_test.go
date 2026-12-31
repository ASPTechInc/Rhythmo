// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package model

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestEncryption(t *testing.T) {
	plain := []byte(`{"version":1,"habits":[{"name":"Read"}]}`)
	file, err := Encrypt(plain, "caf\u00e9 password")
	if err != nil || !IsEncrypted(file) || IsEncrypted(plain) || bytes.Contains(file, []byte("Read")) {
		t.Fatalf("encrypted %s, %v", file, err)
	}
	// The same letter typed in another way
	if got, err := Decrypt(file, "cafe\u0301 password"); err != nil || !bytes.Equal(got, plain) {
		t.Errorf("decrypted %s, %v", got, err)
	}
	if _, err := Decrypt(file, "other password"); err == nil {
		t.Error("a wrong password should be refused")
	}
	if again, _ := Encrypt(plain, "caf\u00e9 password"); bytes.Equal(again, file) {
		t.Error("every file should have a separate salt")
	}

	for old, replacement := range map[string]string{
		cipherName: "none", kdfName: "none", "600000": "999999999999", `"iv": "`: `"iv": "AAAA`, `"version": 1`: `"version": 2`,
	} {
		if _, err := Decrypt([]byte(strings.Replace(string(file), old, replacement, 1)), "caf\u00e9 password"); err == nil {
			t.Errorf("%s instead of %s should be refused", replacement, old)
		}
	}
	if _, err := Decrypt(plain, "password"); err == nil {
		t.Error("a file that is not encrypted should be refused")
	}
}

// web/pages/backup-crypto.test.js opens the same two files.
func TestFilesFromTheWebsiteAndCLI(t *testing.T) {
	for _, name := range []string{"website", "cli"} {
		file, err := os.ReadFile("testdata/" + name + "-backup.json")
		if err != nil {
			t.Fatal(err)
		}
		plain, err := Decrypt(file, "example password")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if backup, err := ParseBackup(plain); err != nil || backup.Habits[0].Name != "Café" {
			t.Errorf("%s: %+v, %v", name, backup, err)
		}
	}
}
