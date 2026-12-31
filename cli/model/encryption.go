// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package model

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"

	"golang.org/x/text/unicode/norm"
)

// Encrypted backups. backup-crypto.js in the web application reads and writes the same
// files and docs/md/backup-format.md describes them, so change all three.

const (
	cipherName    = "AES-256-GCM"
	kdfName       = "PBKDF2-SHA256"
	iterations    = 600_000    // Makes guessing passwords slow
	maxIterations = 10_000_000 // So that a file cannot keep the computer busy for hours

	// MinPassword is the shortest password that a backup can have, in characters.
	MinPassword = 8
)

type encryption struct {
	Cipher     string `json:"cipher"`
	KDF        string `json:"kdf"`
	Iterations int    `json:"iterations"`
	Salt       []byte `json:"salt"` // encoding/json writes these as Base64
	IV         []byte `json:"iv"`
}

type encryptedBackup struct {
	App        string      `json:"app"`
	Version    int         `json:"version"`
	Encryption *encryption `json:"encryption"`
	Data       []byte      `json:"data"`
}

// newCipher turns a password into a key. The salt gives every file a separate key,
// even when the password is the same.
func (e encryption) newCipher(password string) (cipher.AEAD, error) {
	// The same letter can be typed in two ways, e.g. é as one character or as e and an accent
	key, err := pbkdf2.Key(sha256.New, norm.NFC.String(password), e.Salt, e.Iterations, 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// IsEncrypted reports whether a backup file needs a password.
func IsEncrypted(data []byte) bool {
	var file encryptedBackup
	return json.Unmarshal(data, &file) == nil && file.Encryption != nil
}

// Encrypt protects a backup file with a password.
func Encrypt(data []byte, password string) ([]byte, error) {
	e := encryption{Cipher: cipherName, KDF: kdfName, Iterations: iterations, Salt: make([]byte, 16), IV: make([]byte, 12)}
	rand.Read(e.Salt) // Never fails: the program stops if there is no randomness
	rand.Read(e.IV)
	aead, err := e.newCipher(password)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(encryptedBackup{
		App: "rhythmo", Version: BackupVersion, Encryption: &e, Data: aead.Seal(nil, e.IV, data, nil),
	}, "", "  ")
}

// Decrypt returns the backup file inside an encrypted one.
func Decrypt(data []byte, password string) ([]byte, error) {
	var file encryptedBackup
	if err := json.Unmarshal(data, &file); err != nil || file.Encryption == nil {
		return nil, errors.New("this is not an encrypted Rhythmo backup file")
	}
	e := *file.Encryption
	if file.Version != BackupVersion || e.Cipher != cipherName || e.KDF != kdfName ||
		e.Iterations < 1 || e.Iterations > maxIterations || len(e.IV) != 12 {
		return nil, errors.New("this backup is encrypted in a way that this version of Rhythmo does not know")
	}
	aead, err := e.newCipher(password)
	if err != nil {
		return nil, err
	}
	// GCM also notices changes to the file, but cannot tell them from a wrong password
	plain, err := aead.Open(nil, e.IV, file.Data, nil)
	if err != nil {
		return nil, errors.New("the password is wrong or the file is damaged")
	}
	return plain, nil
}
