package main

import (
	"io/fs"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// added is the file's birth time from statx, asked relative to the open folder
// so it stays inside the share. Older kernels and some file systems (FAT, NFS)
// do not keep one, and then the list leaves the column out.
func added(dir *os.File, info fs.FileInfo) (time.Time, bool) {
	if dir == nil {
		return time.Time{}, false
	}
	var st unix.Statx_t
	if err := unix.Statx(int(dir.Fd()), info.Name(), unix.AT_SYMLINK_NOFOLLOW, unix.STATX_BTIME, &st); err != nil || st.Mask&unix.STATX_BTIME == 0 {
		return time.Time{}, false
	}
	return time.Unix(st.Btime.Sec, int64(st.Btime.Nsec)), true
}
