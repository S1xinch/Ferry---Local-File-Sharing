package main

import (
	"errors"
	"os"

	"golang.org/x/sys/windows/registry"
)

// shareMenuKey adds "Share with Ferry" to the right-click menu of folders in
// File Explorer, for this user only, so no administrator is needed. On
// Windows 11 it is under "Show more options"; the short menu only takes
// packaged apps.
const shareMenuKey = `Software\Classes\Directory\shell\Ferry`

const hasShareMenu = true

func setShareMenu(on bool, label string) error {
	if !on {
		for _, k := range []string{shareMenuKey + `\command`, shareMenuKey} {
			if err := registry.DeleteKey(registry.CURRENT_USER, k); err != nil && !errors.Is(err, registry.ErrNotExist) {
				return err
			}
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, shareMenuKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if err := k.SetStringValue("", label); err != nil {
		return err
	}
	k.SetStringValue("Icon", `"`+exe+`",0`)
	c, _, err := registry.CreateKey(registry.CURRENT_USER, shareMenuKey+`\command`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer c.Close()
	return c.SetStringValue("", `"`+exe+`" `+shareFlag+` "%1"`)
}
