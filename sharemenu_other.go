//go:build !windows

package main

// On a Mac "Share with Ferry" is a Finder service declared in Info.plist
// (see tray_darwin.go), which people turn on or off in System Settings.
// Linux has none.

const hasShareMenu = false

func setShareMenu(on bool, label string) error { return nil }
