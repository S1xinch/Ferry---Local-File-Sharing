package main

import (
	"errors"
	"os"

	"golang.org/x/sys/windows/registry"
)

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

// setOpenAtLogin adds Ferry to the programs Windows opens at sign-in, for
// this user only, so no administrator is needed.
func setOpenAtLogin(on bool) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		if err := k.DeleteValue("Ferry"); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	// --background: only the tray icon, no window, at sign-in.
	return k.SetStringValue("Ferry", `"`+exe+`" `+backgroundFlag)
}
