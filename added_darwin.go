package main

import (
	"io/fs"
	"os"
	"syscall"
	"time"
)

// added is the file's birth time, which APFS and HFS+ keep for every file.
func added(_ *os.File, info fs.FileInfo) (time.Time, bool) {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Birthtimespec.Sec == 0 {
		return time.Time{}, false
	}
	return time.Unix(st.Birthtimespec.Unix()), true
}
