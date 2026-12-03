package main

import (
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Receive mode never deletes: files removed or replaced on this computer go
// into .ferry-removed/<time>/. This lists them so they can be put back, and
// clears out ones older than removedKeep unless Settings says to keep them.

const (
	removedKeep  = 30 * 24 * time.Hour
	removedMax   = 200 // most a list shows
	stampLayout  = "2006-01-02 15-04-05"
	restoredMark = " (restored)"
)

type removedFile struct {
	Stamp string `json:"stamp"` // the folder under .ferry-removed, the time it moved
	Path  string `json:"path"`  // slash-separated, as it was in the folder
	Size  int64  `json:"size"`
	When  string `json:"when"` // for the window, like "3 Dec 14:05"
}

// listRemoved returns the moved-aside files in dest, newest first.
func listRemoved(dest string) []removedFile {
	trash := filepath.Join(dest, mirrorTrashDir)
	stamps, _ := os.ReadDir(trash)
	sort.Slice(stamps, func(i, j int) bool { return stamps[i].Name() > stamps[j].Name() })
	out := []removedFile{}
	for _, st := range stamps {
		when, err := time.ParseInLocation(stampLayout, st.Name(), time.Local)
		if !st.IsDir() || err != nil {
			continue
		}
		root := filepath.Join(trash, st.Name())
		filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || len(out) >= removedMax {
				return nil
			}
			info, err := d.Info()
			if err != nil || !info.Mode().IsRegular() {
				return nil
			}
			rel, _ := filepath.Rel(root, p)
			out = append(out, removedFile{Stamp: st.Name(), Path: filepath.ToSlash(rel), Size: info.Size(), When: when.Format("2 Jan 15:04")})
			return nil
		})
		if len(out) >= removedMax {
			break
		}
	}
	return out
}

// restoreRemoved puts a moved-aside file back. If the folder has something at
// that path again, or the other computer still has a file there (the next
// check would move ours aside again), it comes back as "name (restored).ext".
// It returns the path it was restored to.
func restoreRemoved(dest, stamp, rel string) (string, error) {
	if _, err := time.Parse(stampLayout, stamp); err != nil {
		return "", errors.New("bad request")
	}
	local := filepath.FromSlash(rel)
	if rel == "" || !filepath.IsLocal(local) || mirrorOwnFile(rel) {
		return "", errors.New("bad request")
	}
	src := filepath.Join(dest, mirrorTrashDir, stamp, local)
	if info, err := os.Lstat(src); err != nil || !info.Mode().IsRegular() {
		return "", errors.New("that file is not in .ferry-removed any more")
	}
	target := filepath.Join(dest, local)
	_, taken := os.Lstat(target)
	if taken == nil || loadMirrorState(dest)[rel] {
		target = freeRestoredName(target)
		if target == "" {
			return "", errors.New("could not find a free name to restore it as")
		}
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", err
	}
	if err := os.Rename(src, target); err != nil {
		return "", err
	}
	// Tidy empty folders left behind in the trash.
	for d := filepath.Dir(src); d != filepath.Join(dest, mirrorTrashDir); d = filepath.Dir(d) {
		if os.Remove(d) != nil {
			break
		}
	}
	back, _ := filepath.Rel(dest, target)
	return filepath.ToSlash(back), nil
}

func freeRestoredName(p string) string {
	ext := filepath.Ext(p)
	stem := strings.TrimSuffix(p, ext)
	for i := 1; i < 100; i++ {
		n := stem + restoredMark + ext
		if i > 1 {
			n = stem + " (restored " + strconv.Itoa(i) + ")" + ext
		}
		if _, err := os.Lstat(n); os.IsNotExist(err) {
			return n
		}
	}
	return ""
}

// cleanRemoved deletes moved-aside folders older than removedKeep.
func cleanRemoved(dest string, now time.Time) {
	trash := filepath.Join(dest, mirrorTrashDir)
	stamps, _ := os.ReadDir(trash)
	for _, st := range stamps {
		when, err := time.ParseInLocation(stampLayout, st.Name(), time.Local)
		if st.IsDir() && err == nil && now.Sub(when) > removedKeep {
			if os.RemoveAll(filepath.Join(trash, st.Name())) == nil {
				logf("Cleared files moved aside on %s (older than 30 days)", when.Format("2 Jan 2006"))
			}
		}
	}
}

// mirrorFolder is the receive folder: the running one, or the last one used.
func (a *app) mirrorFolder() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.mir != nil {
		return a.mir.dest
	}
	return a.settings.MirrorFolder
}

func (a *app) removedList(r *http.Request) (any, error) {
	dest := a.mirrorFolder()
	if dest == "" {
		return map[string]any{"files": []removedFile{}}, nil
	}
	return map[string]any{"files": listRemoved(dest)}, nil
}

func (a *app) removedRestore(r *http.Request) (any, error) {
	var in struct {
		Stamp string `json:"stamp"`
		Path  string `json:"path"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	dest := a.mirrorFolder()
	if dest == "" {
		return nil, errors.New("there is no receive folder yet")
	}
	back, err := restoreRemoved(dest, in.Stamp, in.Path)
	if err != nil {
		return nil, err
	}
	logf("Restored %s", back)
	return map[string]string{"path": back}, nil
}
