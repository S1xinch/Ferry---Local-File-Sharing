package main

import (
	"archive/zip"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"v0.1.2", "0.1.1", true},
		{"0.1.1", "0.1.1", false},
		{"v0.1.0", "0.1.1", false},
		{"v1.0.0", "0.9.9", true},
		{"v0.10.0", "0.9.0", true},
		{"nonsense", "0.1.1", false},
		{"v0.1.2", "dev", false},
	}
	for _, c := range cases {
		if got := newer(c.latest, c.current); got != c.want {
			t.Errorf("newer(%q, %q) = %v, want %v", c.latest, c.current, got, c.want)
		}
	}
}

func TestAssetFor(t *testing.T) {
	if got := assetFor("darwin", "arm64"); got != "ferry-mac.zip" {
		t.Errorf("mac: got %q", got)
	}
	if got := assetFor("windows", "amd64"); got != "ferry-windows-x64.exe" {
		t.Errorf("windows: got %q", got)
	}
	if got := assetFor("plan9", "amd64"); got != "" {
		t.Errorf("unknown platform should have no asset, got %q", got)
	}
}

func writeZip(t *testing.T, path string, files map[string]string, mode os.FileMode) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, body := range files {
		h := &zip.FileHeader{Name: name, Method: zip.Deflate}
		h.SetMode(mode)
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	zw.Close()
	f.Close()
}

func TestUnzipRefusesPathsOutsideFolder(t *testing.T) {
	dir := t.TempDir()
	zp := filepath.Join(dir, "bad.zip")
	writeZip(t, zp, map[string]string{"../evil.txt": "x"}, 0o644)
	if err := unzipApp(zp, filepath.Join(dir, "out")); err == nil {
		t.Fatal("expected an error for a path that escapes the folder")
	}
	if _, err := os.Stat(filepath.Join(dir, "evil.txt")); err == nil {
		t.Fatal("file was written outside the update folder")
	}
}

func TestUnzipKeepsProgramRunnable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes are not kept on Windows")
	}
	dir := t.TempDir()
	zp := filepath.Join(dir, "ok.zip")
	writeZip(t, zp, map[string]string{"Ferry.app/Contents/MacOS/ferry": "bin"}, 0o644)
	out := filepath.Join(dir, "out")
	if err := unzipApp(zp, out); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(out, "Ferry.app", "Contents", "MacOS", "ferry"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o100 == 0 {
		t.Errorf("program lost its execute bit: %v", info.Mode())
	}
}

func TestCheckDownloadRejectsNonPrograms(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "ferry-windows-x64.exe")
	os.WriteFile(p, []byte("<html>not a program</html>"), 0o600)
	if err := checkDownload(p, "ferry-windows-x64.exe"); err == nil {
		t.Fatal("an HTML page must not pass as a Windows program")
	}
}

func TestMacBundle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Mac paths use forward slashes")
	}
	cases := []struct {
		exe     string
		bundle  string
		problem bool
	}{
		{"/Applications/Ferry.app/Contents/MacOS/ferry", "/Applications/Ferry.app", false},
		{"/private/var/folders/x/T/AppTranslocation/ABC/d/Ferry.app/Contents/MacOS/ferry", "", true},
		{"/usr/local/bin/ferry", "", true},
	}
	for _, c := range cases {
		b, why := macBundle(c.exe)
		if b != c.bundle || (why != "") != c.problem {
			t.Errorf("%s: got %q %q", c.exe, b, why)
		}
	}
}

// The Dock follows an app's folder, so an update must keep Ferry.app the
// same folder and only swap what is inside it.
func TestSwapBundleKeepsTheSameFolder(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("uses ditto, which only Macs have")
	}
	dir := t.TempDir()
	app := func(name, marker string) string {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Join(p, "Contents"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(p, "Contents", "marker"), []byte(marker), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	bundle, newApp := app("Ferry.app", "old"), app("download/Ferry.app", "new")
	before, err := os.Stat(bundle)
	if err != nil {
		t.Fatal(err)
	}
	if err := swapBundle(bundle, newApp); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(bundle)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(before, after) {
		t.Error("Ferry.app was replaced by a different folder, the Dock would lose it")
	}
	for path, want := range map[string]string{
		filepath.Join(bundle, "Contents", "marker"):        "new",
		filepath.Join(bundle+".old", "Contents", "marker"): "old",
	} {
		if b, err := os.ReadFile(path); err != nil || string(b) != want {
			t.Errorf("%s = %q, %v; want %q", path, b, err, want)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "Ferry.app.new")); !os.IsNotExist(err) {
		t.Error("Ferry.app.new was left behind")
	}
}

func TestCheckSum(t *testing.T) {
	file := filepath.Join(t.TempDir(), "ferry-linux-x64")
	if err := os.WriteFile(file, []byte("\x7fELF pretend program"), 0o600); err != nil {
		t.Fatal(err)
	}
	good, err := fileSum(file)
	if err != nil {
		t.Fatal(err)
	}
	serve := func(body string) string {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, body)
		}))
		t.Cleanup(srv.Close)
		return srv.URL
	}
	other := strings.Repeat("0", 64)
	if err := checkSum(file, "ferry-linux-x64", serve(other+"  ferry-mac.zip\n"+good+"  ferry-linux-x64\n")); err != nil {
		t.Errorf("matching checksum refused: %v", err)
	}
	if err := checkSum(file, "ferry-linux-x64", serve(good+" *ferry-linux-x64\n")); err != nil {
		t.Errorf("binary-mode line refused: %v", err)
	}
	if err := checkSum(file, "ferry-linux-x64", serve(other+"  ferry-linux-x64\n")); !errors.Is(err, errMismatch) {
		t.Errorf("wrong checksum: got %v, want mismatch", err)
	}
	if err := checkSum(file, "ferry-linux-x64", serve(good+"  ferry-mac.zip\n")); !errors.Is(err, errMismatch) {
		t.Errorf("missing line: got %v, want mismatch", err)
	}
}

// The new copy must only be opened after the old one has gone.
func TestMacRelaunchWaitsForTheOldCopy(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs /bin/sh")
	}
	start := time.Now()
	old := exec.Command("sleep", "0.5")
	if err := old.Start(); err != nil {
		t.Fatal(err)
	}
	go old.Wait()

	cmd := macRelaunch("unused", old.Process.Pid)
	// Swap "open" for a stand-in that does nothing.
	cmd.Args[2] = strings.Replace(cmd.Args[2], `exec open "$2"`, `true`, 1)
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if waited := time.Since(start); waited < 500*time.Millisecond {
		t.Errorf("opened after %v, before the old copy exited", waited)
	}
}
