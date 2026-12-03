package main

import (
	"errors"

	"github.com/zalando/go-keyring"
)

// Saved passwords for the Transfer files page live in the computer's own
// password store: Windows Credential Manager, the Mac Keychain, or the Linux
// Secret Service. Ferry's own files never hold a password.

const keyringService = "Ferry"

// The password store, swappable in tests.
var (
	keyringGet    = keyring.Get
	keyringSet    = keyring.Set
	keyringDelete = keyring.Delete
)

// savedPassword returns the stored password for a connection key, or "".
func savedPassword(key string) string {
	pw, err := keyringGet(keyringService, key)
	if err != nil {
		return ""
	}
	return pw
}

func savePassword(key, pw string) error {
	if err := keyringSet(keyringService, key, pw); err != nil {
		logf("Could not save the password in this computer's password store: %v", err)
		return errors.New("could not save the password on this computer, so you will need to type it next time")
	}
	return nil
}

func forgetPassword(key string) {
	if err := keyringDelete(keyringService, key); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		logf("Could not remove a saved password: %v", err)
	}
}
