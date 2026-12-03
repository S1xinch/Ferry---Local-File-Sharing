package main

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// The local pane on the Transfer page: new folder, rename and delete on this
// computer. Delete moves things to the Recycle Bin or Trash; only when that is
// not possible does the window ask before deleting for good.

// errNoTrash means this computer's Recycle Bin or Trash could not take the item.
var errNoTrash = errors.New("could not move it to the trash")

// localDir checks a folder path sent by the window.
func localDir(p string) (string, error) {
	if p == "" || p == drivesPath || !filepath.IsAbs(p) {
		return "", errors.New("open a folder first")
	}
	return filepath.Clean(p), nil
}

func (a *app) localMkdir(r *http.Request) (any, error) {
	var in struct {
		Dir  string `json:"dir"`
		Name string `json:"name"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	dir, err := localDir(in.Dir)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if !safeName(name) {
		return nil, errors.New("folder names cannot contain / or \\")
	}
	if err := os.Mkdir(filepath.Join(dir, name), 0o755); err != nil {
		return nil, friendlyLocalError(err)
	}
	return map[string]bool{"ok": true}, nil
}

func (a *app) localRename(r *http.Request) (any, error) {
	var in struct {
		Dir  string `json:"dir"`
		From string `json:"from"`
		To   string `json:"to"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	dir, err := localDir(in.Dir)
	if err != nil {
		return nil, err
	}
	to := strings.TrimSpace(in.To)
	if !safeName(in.From) || !safeName(to) {
		return nil, errors.New("names cannot contain / or \\")
	}
	from, dest := filepath.Join(dir, in.From), filepath.Join(dir, to)
	// Rename replaces silently on some systems; never do that to someone's file.
	// A change of capitals only (photo.JPG to photo.jpg) is the same file.
	if _, err := os.Lstat(dest); err == nil && !strings.EqualFold(in.From, to) {
		return nil, errors.New("there is already something called " + to + " here")
	}
	if err := os.Rename(from, dest); err != nil {
		return nil, friendlyLocalError(err)
	}
	return map[string]bool{"ok": true}, nil
}

func (a *app) localDelete(r *http.Request) (any, error) {
	var in struct {
		Dir     string        `json:"dir"`
		Items   []remoteEntry `json:"items"`
		Forever bool          `json:"forever"` // the person agreed to delete for good
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	dir, err := localDir(in.Dir)
	if err != nil {
		return nil, err
	}
	var left []string
	for _, it := range in.Items {
		if !safeName(it.Name) {
			return nil, errors.New("bad name")
		}
		p := filepath.Join(dir, it.Name)
		if in.Forever {
			err = os.RemoveAll(p)
		} else {
			err = moveToTrash(p)
		}
		if errors.Is(err, errNoTrash) {
			left = append(left, it.Name)
			continue
		}
		if err != nil {
			return nil, friendlyLocalError(err)
		}
		if in.Forever {
			logf("Deleted %s for good", p)
		} else {
			logf("Moved %s to the trash", p)
		}
	}
	// The window asks about these and sends them again with forever set.
	return map[string]any{"ok": len(left) == 0, "noTrash": left}, nil
}

func friendlyLocalError(err error) error {
	switch {
	case errors.Is(err, os.ErrExist):
		return errors.New("there is already something with that name here")
	case errors.Is(err, os.ErrNotExist):
		return errors.New("it is not there any more. Refresh to see the folder as it is now")
	case errors.Is(err, os.ErrPermission):
		return errors.New("this computer does not allow Ferry to change that")
	}
	return err
}
