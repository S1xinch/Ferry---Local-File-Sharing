package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRestoreRemoved(t *testing.T) {
	dest := t.TempDir()
	stamp := time.Now().Format(stampLayout)
	put := func(rel, body string) {
		p := filepath.Join(dest, mirrorTrashDir, stamp, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(body), 0o644)
	}
	put("notes.txt", "mine")
	put("Photos/a.jpg", "photo")
	// The other computer has a different notes.txt, so ours comes back beside it.
	os.WriteFile(filepath.Join(dest, "notes.txt"), []byte("theirs"), 0o644)
	saveMirrorState(dest, map[string]bool{"notes.txt": true})

	list := listRemoved(dest)
	if len(list) != 2 {
		t.Fatalf("listed %d files, want 2: %+v", len(list), list)
	}
	back, err := restoreRemoved(dest, stamp, "notes.txt")
	if err != nil || back != "notes (restored).txt" {
		t.Fatalf("restore notes.txt: %q %v", back, err)
	}
	if got, _ := os.ReadFile(filepath.Join(dest, "notes.txt")); string(got) != "theirs" {
		t.Fatalf("the other computer's file was touched: %q", got)
	}
	if got, _ := os.ReadFile(filepath.Join(dest, "notes (restored).txt")); string(got) != "mine" {
		t.Fatalf("restored file: %q", got)
	}
	back, err = restoreRemoved(dest, stamp, "Photos/a.jpg")
	if err != nil || back != "Photos/a.jpg" {
		t.Fatalf("restore a.jpg: %q %v", back, err)
	}
	if _, err := os.Stat(filepath.Join(dest, mirrorTrashDir, stamp)); !os.IsNotExist(err) {
		t.Fatalf("empty trash folder left behind")
	}
	if _, err := restoreRemoved(dest, stamp, "../outside.txt"); err == nil {
		t.Fatal("a path outside the folder was accepted")
	}
	if _, err := restoreRemoved(dest, "nonsense", "notes.txt"); err == nil {
		t.Fatal("a made-up time folder was accepted")
	}
}

func TestCleanRemoved(t *testing.T) {
	dest := t.TempDir()
	now := time.Now()
	old := now.Add(-31 * 24 * time.Hour).Format(stampLayout)
	recent := now.Add(-time.Hour).Format(stampLayout)
	for _, s := range []string{old, recent, "my own folder"} {
		os.MkdirAll(filepath.Join(dest, mirrorTrashDir, s), 0o755)
	}
	cleanRemoved(dest, now)
	if _, err := os.Stat(filepath.Join(dest, mirrorTrashDir, old)); !os.IsNotExist(err) {
		t.Error("31-day-old folder was kept")
	}
	for _, s := range []string{recent, "my own folder"} {
		if _, err := os.Stat(filepath.Join(dest, mirrorTrashDir, s)); err != nil {
			t.Errorf("%s was removed", s)
		}
	}
}
