package main

import (
	"io/fs"
	"os"
	"syscall"
	"time"
)

// added is when a file was created on this computer, which Windows keeps for
// every file. Copying a file in gives it a new creation time, so it reads as
// "date added".
func added(_ *os.File, info fs.FileInfo) (time.Time, bool) {
	d, ok := info.Sys().(*syscall.Win32FileAttributeData)
	if !ok || d.CreationTime.Nanoseconds() == 0 {
		return time.Time{}, false
	}
	return time.Unix(0, d.CreationTime.Nanoseconds()), true
}
