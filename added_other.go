//go:build !windows && !darwin && !linux

package main

import (
	"io/fs"
	"os"
	"time"
)

func added(*os.File, fs.FileInfo) (time.Time, bool) { return time.Time{}, false }
