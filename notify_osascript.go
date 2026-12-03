package main

import "os/exec"

// osascriptNote is the Mac notification for builds that cannot use the
// system's own (no cgo, or not running from Ferry.app). The texts go in as
// arguments so quotes in them cannot break the script.
func osascriptNote(title, body string) *exec.Cmd {
	return exec.Command("osascript",
		"-e", "on run argv",
		"-e", "display notification (item 2 of argv) with title (item 1 of argv)",
		"-e", "end run", title, body)
}
