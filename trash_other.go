//go:build !windows && !(darwin && cgo)

package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"time"
)

// moveToTrash follows the freedesktop.org trash layout used by Linux desktops:
// the item goes into Trash/files and a note of where it came from into
// Trash/info, so the file manager can restore it. A Mac build without cgo
// moves it into ~/.Trash instead.
func moveToTrash(p string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return errNoTrash
	}
	if runtime.GOOS == "darwin" {
		dest, err := freeTrashName(filepath.Join(home, ".Trash"), filepath.Base(p))
		if err != nil || os.Rename(p, dest) != nil {
			return errNoTrash
		}
		return nil
	}
	trash := filepath.Join(home, ".local", "share", "Trash")
	if x := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(x) {
		trash = filepath.Join(x, "Trash")
	}
	files, info := filepath.Join(trash, "files"), filepath.Join(trash, "info")
	if os.MkdirAll(files, 0o700) != nil || os.MkdirAll(info, 0o700) != nil {
		return errNoTrash
	}
	dest, err := freeTrashName(files, filepath.Base(p))
	if err != nil {
		return errNoTrash
	}
	name := filepath.Base(dest)
	note := fmt.Sprintf("[Trash Info]\nPath=%s\nDeletionDate=%s\n",
		(&url.URL{Path: p}).EscapedPath(), time.Now().Format("2006-01-02T15:04:05"))
	notePath := filepath.Join(info, name+".trashinfo")
	if os.WriteFile(notePath, []byte(note), 0o600) != nil {
		return errNoTrash
	}
	// Rename fails across drives (a USB stick): then the window asks instead.
	if os.Rename(p, dest) != nil {
		os.Remove(notePath)
		return errNoTrash
	}
	return nil
}

// freeTrashName picks a name not used in dir yet: "a.txt", "a.2.txt", ...
func freeTrashName(dir, name string) (string, error) {
	ext := filepath.Ext(name)
	stem := name[:len(name)-len(ext)]
	for i := 1; i < 1000; i++ {
		n := name
		if i > 1 {
			n = stem + "." + strconv.Itoa(i) + ext
		}
		p := filepath.Join(dir, n)
		if _, err := os.Lstat(p); os.IsNotExist(err) {
			return p, nil
		}
	}
	return "", errNoTrash
}
