//go:build !windows

package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"runtime"
)

// setOpenAtLogin makes Ferry open when this user signs in: a LaunchAgent on
// Mac, an autostart entry on Linux desktops.
func setOpenAtLogin(on bool) error {
	file, body, err := loginEntry()
	if err != nil {
		return err
	}
	if !on {
		if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(body), 0o644)
}

func loginEntry() (file, body string, err error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", err
	}
	exe, err := os.Executable()
	if err != nil {
		return "", "", err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return "", "", err
	}
	if runtime.GOOS == "darwin" {
		// Open the app bundle the normal way, so the Dock and the menu bar
		// treat it like any app. Without a bundle, run the program itself.
		// --background: only the menu bar icon, no window, at sign-in.
		args := []string{exe, backgroundFlag}
		if bundle, why := macBundle(exe); why == "" {
			args = []string{"/usr/bin/open", "-a", bundle, "--args", backgroundFlag}
		}
		list := ""
		for _, a := range args {
			list += "\t\t<string>" + html.EscapeString(a) + "</string>\n"
		}
		body = fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>io.github.s1xinch.ferry</string>
	<key>ProgramArguments</key>
	<array>
%s	</array>
	<key>RunAtLoad</key>
	<true/>
</dict>
</plist>
`, list)
		return filepath.Join(home, "Library", "LaunchAgents", "io.github.s1xinch.ferry.plist"), body, nil
	}
	dir := filepath.Join(home, ".config")
	if x := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(x) {
		dir = x
	}
	body = "[Desktop Entry]\nType=Application\nName=Ferry\nComment=Share files on your Wi-Fi\nExec=\"" + exe + "\"\nTerminal=false\n"
	return filepath.Join(dir, "autostart", "ferry.desktop"), body, nil
}
