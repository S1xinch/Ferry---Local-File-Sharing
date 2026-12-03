//go:build !windows && !(darwin && cgo)

package main

// No tray here (Linux, or a Mac build without cgo): the window works as
// before and Ferry quits when it has been closed and nothing is running.

func trayStart(click func(id string)) bool { return false }
func trayUpdate(m trayMenu)                {}
func copyToClipboard(text string) bool     { return false }

var shareFolderHook func(path string)
