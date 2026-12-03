package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	repoName    = "S1xinch/Ferry---Local-File-Sharing"
	latestAPI   = "https://api.github.com/repos/" + repoName + "/releases/latest"
	downloadPfx = "https://github.com/" + repoName + "/releases/download/"
	maxDownload = 300 << 20 // no Ferry download is anywhere near this
)

// updateState is what the app window shows about updates.
type updateState struct {
	Version  string `json:"version,omitempty"` // the newer version, e.g. "v0.1.2"
	Ready    bool   `json:"ready"`             // downloaded and waiting for a restart
	Checking bool   `json:"checking"`          // a check or download is running
	Status   string `json:"status,omitempty"`  // what the last check found, for the Settings page
}

// updateEvery is how often a running Ferry looks for a new version.
const updateEvery = 6 * time.Hour

// stagedUpdate is a checked new version, ready to be swapped in.
type stagedUpdate struct {
	version string
	path    string // the new program, or on Mac the new Ferry.app
}

// newer reports whether latest is a higher version than current.
// Versions look like "v0.1.2" or "0.1.2".
func newer(latest, current string) bool {
	a, okA := parseVersion(latest)
	b, okB := parseVersion(current)
	if !okA || !okB {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

func parseVersion(s string) ([3]int, bool) {
	var v [3]int
	parts := strings.SplitN(strings.TrimPrefix(strings.TrimSpace(s), "v"), ".", 3)
	if len(parts) != 3 {
		return v, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

// assetFor names the release file for this computer, or "" if there is none.
func assetFor(goos, goarch string) string {
	switch {
	case goos == "darwin":
		return "ferry-mac.zip"
	case goos == "windows" && goarch == "amd64":
		return "ferry-windows-x64.exe"
	case goos == "windows" && goarch == "arm64":
		return "ferry-windows-arm64.exe"
	case goos == "linux" && goarch == "amd64":
		return "ferry-linux-x64"
	case goos == "linux" && goarch == "arm64":
		return "ferry-linux-arm64"
	}
	return ""
}

type release struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

func fetchLatest() (release, error) {
	req, err := http.NewRequest(http.MethodGet, latestAPI, nil)
	if err != nil {
		return release{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Ferry/"+version)
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return release{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return release{}, fmt.Errorf("GitHub answered %s", resp.Status)
	}
	var r release
	err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&r)
	return r, err
}

// updateLoop checks for updates when the app opens and every few hours while
// it runs, as long as automatic checks are on in Settings.
func (a *app) updateLoop() {
	for {
		a.mu.Lock()
		auto := a.settings.Prefs.AutoUpdate
		a.mu.Unlock()
		if auto {
			a.checkForUpdate()
		}
		time.Sleep(updateEvery)
	}
}

// checkNow is the "Check for updates" button. The result shows up in the
// app window's state a moment later.
func (a *app) checkNow(r *http.Request) (any, error) {
	go a.checkForUpdate()
	return map[string]bool{"ok": true}, nil
}

// setUpdate changes the update state shown in the app window.
func (a *app) setUpdate(change func(u *updateState)) {
	a.mu.Lock()
	change(&a.update)
	a.mu.Unlock()
}

// checkForUpdate looks for a newer release. If there is one it downloads it in
// the background; nothing is replaced until the person clicks "Restart to
// update". Failing is fine: the next check tries again.
func (a *app) checkForUpdate() {
	a.mu.Lock()
	if a.update.Checking || a.staged != nil {
		a.mu.Unlock()
		return
	}
	a.update.Checking = true
	a.mu.Unlock()
	L := a.lang()
	a.setUpdate(func(u *updateState) { u.Status = tr(L, "Checking...") })
	done := func(status string) {
		a.setUpdate(func(u *updateState) { u.Checking, u.Status = false, status })
	}

	if version == "dev" {
		done(tr(L, "This is a development copy of Ferry, so it does not update itself."))
		return
	}
	rel, err := fetchLatest()
	if err != nil {
		done(tr(L, "Could not reach GitHub to check. Try again later."))
		return
	}
	checked := " " + tr(L, "Last checked at {time}.", "time", time.Now().Format("15:04"))
	if !newer(rel.Tag, version) {
		done(tr(L, "You have the latest version.") + checked)
		return
	}
	if why := selfUpdateProblem(); why != "" {
		done(tr(L, "Ferry {version} is out, but this copy cannot update itself.", "version", rel.Tag) + " " + tr(L, why))
		return
	}
	want := assetFor(runtime.GOOS, runtime.GOARCH)
	url, sumsURL := "", ""
	for _, as := range rel.Assets {
		if !strings.HasPrefix(as.URL, downloadPfx) {
			continue
		}
		switch as.Name {
		case want:
			url = as.URL
		case sumsFile:
			sumsURL = as.URL
		}
	}
	if url == "" {
		done(tr(L, "Ferry {version} is out, but the download for this computer is not ready yet. Check again in a few minutes.", "version", rel.Tag) + checked)
		return
	}
	a.setUpdate(func(u *updateState) { u.Status = tr(L, "Downloading Ferry {version}...", "version", rel.Tag) })
	path, err := downloadUpdate(url, want, sumsURL)
	if errors.Is(err, errMismatch) {
		logf("Update to %s did not match its published checksum, not installed", rel.Tag)
		done(tr(L, "The download of Ferry {version} did not match what was published, so Ferry did not install it. Try again later.", "version", rel.Tag))
		return
	}
	if err != nil {
		logf("Update to %s could not be downloaded: %v", rel.Tag, err)
		done(tr(L, "Ferry {version} could not be downloaded. Try again later.", "version", rel.Tag))
		return
	}
	a.mu.Lock()
	a.staged = &stagedUpdate{version: rel.Tag, path: path}
	a.update = updateState{Version: rel.Tag, Ready: true,
		Status: tr(L, "Ferry {version} is downloaded. Restart Ferry to switch to it.", "version", rel.Tag)}
	a.mu.Unlock()
	logf("Ferry %s is downloaded and ready to install", rel.Tag)
	a.notes.note(noteUpdate, "", 1, tr(L, "Ferry {version} is downloaded. Open Ferry and choose Restart to update.", "version", rel.Tag))
}

// sumsFile is published with each release: one "<sha256>  <file name>" line
// per download, so a damaged or swapped download is never installed.
const sumsFile = "SHA256SUMS"

var errMismatch = errors.New("the download does not match its published checksum")

// downloadUpdate fetches the new version into the update folder and checks it.
// sumsURL is empty for releases made before checksums were published; those
// are still accepted (with the file-type check only) so nobody gets stuck.
func downloadUpdate(url, asset, sumsURL string) (string, error) {
	dir := filepath.Join(configDir(), "update")
	os.RemoveAll(dir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	file := filepath.Join(dir, asset)
	if err := fetchTo(url, file); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	if err := checkDownload(file, asset); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	if sumsURL == "" {
		logf("This release has no %s, so the update was checked by file type only", sumsFile)
	} else if err := checkSum(file, asset, sumsURL); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	if !strings.HasSuffix(asset, ".zip") {
		return file, nil
	}
	if err := unzipApp(file, dir); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	os.Remove(file)
	bundle := filepath.Join(dir, "Ferry.app")
	if _, err := os.Stat(filepath.Join(bundle, "Contents", "MacOS", "ferry")); err != nil {
		os.RemoveAll(dir)
		return "", errors.New("the download does not contain Ferry")
	}
	return bundle, nil
}

// checkSum compares the downloaded file with its line in the release's
// SHA256SUMS. A missing line counts as a mismatch: the file is not vouched for.
func checkSum(file, asset, sumsURL string) error {
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Get(sumsURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("checksum download failed: %s", resp.Status)
	}
	sums, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return err
	}
	want, ok := sumFor(sums, asset)
	if !ok {
		return errMismatch
	}
	got, err := fileSum(file)
	if err != nil {
		return err
	}
	if got != want {
		return errMismatch
	}
	return nil
}

// sumFor finds asset's checksum in sha256sum output ("<hex>  <name>" or
// "<hex> *<name>").
func sumFor(sums []byte, asset string) (string, bool) {
	for _, line := range strings.Split(string(sums), "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == asset && len(f[0]) == 64 {
			return strings.ToLower(f[0]), true
		}
	}
	return "", false
}

func fileSum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func fetchTo(url, file string) error {
	resp, err := (&http.Client{Timeout: 15 * time.Minute}).Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed: %s", resp.Status)
	}
	out, err := os.OpenFile(file, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(resp.Body, maxDownload+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > maxDownload {
		err = errors.New("the update is too large")
	}
	return err
}

// checkDownload makes sure the file is what it claims to be before anything
// is replaced: a zip for Mac, or a real program for Windows and Linux.
func checkDownload(path, asset string) error {
	if strings.HasSuffix(asset, ".zip") {
		zr, err := zip.OpenReader(path)
		if err != nil {
			return errors.New("the download is not a valid zip file")
		}
		return zr.Close()
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	head := make([]byte, 4)
	io.ReadFull(f, head)
	bad := (strings.HasSuffix(asset, ".exe") && !bytes.HasPrefix(head, []byte("MZ"))) ||
		(strings.HasPrefix(asset, "ferry-linux") && !bytes.HasPrefix(head, []byte("\x7fELF")))
	if bad {
		return errors.New("the download is not a Ferry program")
	}
	return nil
}

// unzipApp extracts the Mac app. Any entry that would land outside dest, or a
// link, is refused.
func unzipApp(zipPath, dest string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		name := filepath.FromSlash(f.Name)
		if !filepath.IsLocal(name) {
			return fmt.Errorf("unexpected file %q in the update", f.Name)
		}
		target := filepath.Join(dest, name)
		mode := f.Mode()
		switch {
		case mode.IsDir():
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		case !mode.IsRegular():
			return fmt.Errorf("unexpected link %q in the update", f.Name)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := writeZipFile(f, target); err != nil {
			return err
		}
	}
	return nil
}

func writeZipFile(f *zip.File, target string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	perm := f.Mode().Perm()
	if strings.Contains(f.Name, "/MacOS/") {
		perm = 0o755 // the program itself must stay runnable
	}
	out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, rc)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return err
}

// selfUpdateProblem says why this copy of Ferry cannot replace itself, or ""
// if it can. Checking first means people get a clear reason instead of an
// update that downloads and then fails to install.
func selfUpdateProblem() string {
	self, err := os.Executable()
	if err == nil {
		self, err = filepath.EvalSymlinks(self)
	}
	if err != nil {
		return phrase("Download the new version from GitHub instead.")
	}
	place := filepath.Dir(self)
	if runtime.GOOS == "darwin" {
		bundle, why := macBundle(self)
		if why != "" {
			return why
		}
		place = filepath.Dir(bundle)
	}
	f, err := os.CreateTemp(place, ".ferry-write-test-*")
	if err != nil {
		if runtime.GOOS == "darwin" {
			return phrase("Ferry is not allowed to change the folder it is in. Move Ferry into your Applications folder and open it from there.")
		}
		return phrase("Ferry is not allowed to change the folder it is in. Move it to a folder you own, like Downloads or Documents.")
	}
	f.Close()
	os.Remove(f.Name())
	return ""
}

// macBundle finds the Ferry.app that holds the running program. macOS runs
// apps opened straight from a download out of a temporary read-only copy
// ("App Translocation"), which can never be updated in place.
func macBundle(self string) (bundle, why string) {
	bundle = filepath.Dir(filepath.Dir(filepath.Dir(self)))
	if filepath.Ext(bundle) != ".app" {
		return "", phrase("This copy of Ferry is not the Mac app. Download the new version from GitHub instead.")
	}
	if strings.Contains(bundle, "/AppTranslocation/") {
		return "", phrase("macOS is running it from a temporary read-only copy. Move Ferry into your Applications folder, then open it from there.")
	}
	return bundle, ""
}

// installUpdate puts the staged version in place and returns what to start
// once this copy of Ferry has closed.
func (a *app) installUpdate() (string, error) {
	a.mu.Lock()
	st := a.staged
	a.mu.Unlock()
	if st == nil {
		return "", errors.New("there is no update ready")
	}
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	if self, err = filepath.EvalSymlinks(self); err != nil {
		return "", err
	}

	target := self
	if runtime.GOOS == "darwin" {
		bundle, why := macBundle(self)
		if why != "" {
			return "", errors.New(why)
		}
		err = swapBundle(bundle, st.path)
		target = bundle
	} else {
		err = swapBinary(self, st.path)
	}
	if err != nil {
		return "", fmt.Errorf("could not replace Ferry, move it into your Applications folder (or a folder you own) and try again: %w", err)
	}
	a.mu.Lock()
	a.staged = nil
	a.update = updateState{}
	a.mu.Unlock()
	logf("Updated Ferry to %s, restarting", st.version)
	return target, nil
}

// swapBinary renames the running program aside (allowed on Windows too) and
// moves the new one into its place. If the second step fails, it puts the
// old one back.
func swapBinary(exe, newPath string) error {
	tmp := exe + ".new"
	if err := copyFile(newPath, tmp); err != nil {
		return err
	}
	old := exe + ".old"
	os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, exe); err != nil {
		os.Rename(old, exe)
		return err
	}
	return nil
}

// swapBundle copies the new app next to the old one (ditto keeps its
// signature and permissions), then swaps their Contents folders. Ferry.app
// itself stays the same folder: the Dock remembers apps by folder, not by
// name, so renaming it aside left the Dock pointing at Ferry.app.old and
// showed the updated app as a second icon.
func swapBundle(bundle, newApp string) error {
	staged := filepath.Join(filepath.Dir(bundle), "Ferry.app.new")
	os.RemoveAll(staged)
	if out, err := exec.Command("ditto", newApp, staged).CombinedOutput(); err != nil {
		os.RemoveAll(staged)
		return fmt.Errorf("%v: %s", err, bytes.TrimSpace(out))
	}
	old := bundle + ".old"
	os.RemoveAll(old)
	if err := os.Mkdir(old, 0o755); err != nil {
		os.RemoveAll(staged)
		return err
	}
	cur, next, aside := filepath.Join(bundle, "Contents"), filepath.Join(staged, "Contents"), filepath.Join(old, "Contents")
	if err := os.Rename(cur, aside); err != nil {
		os.RemoveAll(staged)
		return err
	}
	if err := os.Rename(next, cur); err != nil {
		os.Rename(aside, cur)
		return err
	}
	os.RemoveAll(staged)
	now := time.Now()
	os.Chtimes(bundle, now, now) // so macOS reads the new version number
	// The old copy is still running from Ferry.app.old/Contents, so it is
	// removed the next time Ferry opens rather than now.
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return err
}

// cleanupUpdateLeftovers removes files from earlier updates. Files still in
// use (on Windows) fail to delete and are tried again next time.
func cleanupUpdateLeftovers() {
	if version == "dev" {
		return
	}
	os.RemoveAll(filepath.Join(configDir(), "update"))
	self, err := os.Executable()
	if err != nil {
		return
	}
	if self, err = filepath.EvalSymlinks(self); err != nil {
		return
	}
	os.Remove(self + ".old")
	os.Remove(self + ".new")
	if runtime.GOOS == "darwin" {
		bundle := filepath.Dir(filepath.Dir(filepath.Dir(self)))
		if filepath.Ext(bundle) == ".app" {
			os.RemoveAll(bundle + ".old")
			os.RemoveAll(filepath.Join(filepath.Dir(bundle), "Ferry.app.new"))
		}
	}
}

// startProgram opens a new copy of Ferry after this one has closed.
func startProgram(target string) {
	cmd := exec.Command(target)
	if runtime.GOOS == "darwin" {
		cmd = macRelaunch(target, os.Getpid())
	}
	hideWindow(cmd)
	cmd.Start()
}

// macRelaunch opens the app once this copy (pid) has exited, waiting up to
// 10 seconds. Opening it while the old copy still runs (the old way, with
// open -n) gave the Dock two Ferrys at once, and the new one could end up
// as a separate icon from the one kept in the Dock.
func macRelaunch(bundle string, pid int) *exec.Cmd {
	const script = `i=0; while kill -0 "$1" 2>/dev/null && [ $i -lt 50 ]; do sleep 0.2; i=$((i+1)); done; exec open "$2"`
	return exec.Command("/bin/sh", "-c", script, "sh", strconv.Itoa(pid), bundle)
}

func (a *app) updateNow(r *http.Request) (any, error) {
	target, err := a.installUpdate()
	if err != nil {
		logf("Update could not be installed: %v", err)
		msg := tr(a.lang(), "The update could not be installed: {why}", "why", err.Error())
		a.setUpdate(func(u *updateState) { u.Status = msg })
		return nil, err
	}
	a.mu.Lock()
	a.relaunch = target
	a.mu.Unlock()
	go func() {
		time.Sleep(300 * time.Millisecond) // let this reply reach the window first
		a.stopApp()
	}()
	return map[string]bool{"ok": true}, nil
}
