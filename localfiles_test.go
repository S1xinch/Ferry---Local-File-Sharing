package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLocalMkdirRename(t *testing.T) {
	_, h := remoteTestApp(t)
	dir := t.TempDir()
	call(t, h, "/api/local/mkdir", map[string]any{"dir": dir, "name": "Photos"})
	if st, err := os.Stat(filepath.Join(dir, "Photos")); err != nil || !st.IsDir() {
		t.Fatalf("folder not made: %v", err)
	}
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b"), 0o644)
	// Renaming onto an existing file is refused, never overwritten.
	if code, _ := panelCall(t, h, "POST", "/api/local/rename", `{"dir":`+quote(dir)+`,"from":"a.txt","to":"b.txt"}`); code != 400 {
		t.Fatalf("rename over a file: got %d, want 400", code)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "b.txt")); string(got) != "b" {
		t.Fatalf("b.txt was replaced")
	}
	call(t, h, "/api/local/rename", map[string]any{"dir": dir, "from": "a.txt", "to": "c.txt"})
	if _, err := os.Stat(filepath.Join(dir, "c.txt")); err != nil {
		t.Fatalf("rename: %v", err)
	}
	// Names that leave the folder are refused.
	if code, _ := panelCall(t, h, "POST", "/api/local/mkdir", `{"dir":`+quote(dir)+`,"name":"../x"}`); code != 400 {
		t.Fatalf("mkdir with ../: got %d", code)
	}
	if code, _ := panelCall(t, h, "POST", "/api/local/mkdir", `{"dir":":drives","name":"x"}`); code != 400 {
		t.Fatalf("mkdir in the drives list: got %d", code)
	}
}

func TestLocalDeleteForever(t *testing.T) {
	_, h := remoteTestApp(t)
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "Old", "deep"), 0o755)
	os.WriteFile(filepath.Join(dir, "Old", "deep", "x.txt"), []byte("x"), 0o644)
	call(t, h, "/api/local/delete", map[string]any{"dir": dir, "forever": true, "items": []map[string]any{{"name": "Old", "dir": true}}})
	if _, err := os.Stat(filepath.Join(dir, "Old")); !os.IsNotExist(err) {
		t.Fatalf("folder still there: %v", err)
	}
}

// TestMoveToTrash uses the real Recycle Bin or Trash, so it only runs where
// that is safe to touch: CI machines, or when asked for.
func TestMoveToTrash(t *testing.T) {
	if os.Getenv("CI") == "" && os.Getenv("FERRY_TEST_TRASH") == "" {
		t.Skip("set FERRY_TEST_TRASH=1 to try the real trash")
	}
	if runtime.GOOS == "linux" {
		t.Setenv("XDG_DATA_HOME", t.TempDir())
	}
	dir := t.TempDir()
	if runtime.GOOS == "linux" {
		// Same drive as the trash, as on a real desktop.
		dir = filepath.Join(os.Getenv("XDG_DATA_HOME"), "work")
		os.MkdirAll(dir, 0o755)
	}
	p := filepath.Join(dir, "ferry trash test.txt")
	os.WriteFile(p, []byte("bin me"), 0o644)
	if err := moveToTrash(p); err != nil {
		t.Fatalf("moveToTrash: %v", err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatalf("file still there after moving to the trash")
	}
	if runtime.GOOS == "linux" {
		info := filepath.Join(os.Getenv("XDG_DATA_HOME"), "Trash", "info", "ferry trash test.txt.trashinfo")
		if _, err := os.Stat(info); err != nil {
			t.Fatalf("no trash note: %v", err)
		}
	}
}

func TestWindowsDrives(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the drives list is Windows only")
	}
	_, h := remoteTestApp(t)
	out := call(t, h, "/api/local/list", map[string]any{"path": drivesPath})
	found := false
	for _, e := range out["entries"].([]any) {
		if e.(map[string]any)["name"] == `C:\` {
			found = true
		}
	}
	if !found {
		t.Fatalf("C:\\ is not in the drives list: %v", out)
	}
	out = call(t, h, "/api/local/list", map[string]any{"path": drivesPath, "name": `C:\`})
	if out["path"] != `C:\` || out["up"] != drivesPath {
		t.Fatalf("opening C:\\: %v", out)
	}
}

func quote(s string) string {
	b := []byte{'"'}
	for _, r := range s {
		if r == '"' || r == '\\' {
			b = append(b, '\\')
		}
		b = append(b, string(r)...)
	}
	return string(append(b, '"'))
}
