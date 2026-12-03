//go:build linux

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenAtLoginLinux(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := setOpenAtLogin(true); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "autostart", "ferry.desktop")
	got, err := os.ReadFile(file)
	if err != nil || !strings.Contains(string(got), "Exec=") {
		t.Fatalf("autostart entry: %q %v", got, err)
	}
	if err := setOpenAtLogin(false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("entry still there after turning it off")
	}
	if err := setOpenAtLogin(false); err != nil {
		t.Fatalf("turning off twice: %v", err)
	}
}
