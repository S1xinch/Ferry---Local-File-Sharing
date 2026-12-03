//go:build !windows && !(darwin && cgo)

package main

import (
	"os/exec"
	"runtime"
)

// systemNotify shows a notification with the tools the system has: Linux
// desktops have notify-send, and a Mac build without cgo asks osascript.
func systemNotify(title, body string) {
	var cmd *exec.Cmd
	switch {
	case runtime.GOOS == "darwin":
		cmd = osascriptNote(title, body)
	default:
		path, err := exec.LookPath("notify-send")
		if err != nil {
			return
		}
		cmd = exec.Command(path, "--app-name=Ferry", title, body)
	}
	if err := cmd.Start(); err == nil {
		go cmd.Wait()
	}
}

func closeNotifications() {}

var noteClicked func() // clicks cannot be told apart here
