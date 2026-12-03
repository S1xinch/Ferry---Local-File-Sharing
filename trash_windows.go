package main

import (
	"syscall"
	"unsafe"
)

var procSHFileOperation = syscall.NewLazyDLL("shell32.dll").NewProc("SHFileOperationW")

// shFileOp is SHFILEOPSTRUCTW. Ferry is only built for 64-bit Windows, where
// the C layout matches Go's.
type shFileOp struct {
	hwnd    uintptr
	wFunc   uint32
	from    *uint16
	to      *uint16
	flags   uint16
	aborted int32
	maps    uintptr
	title   *uint16
}

const (
	foDelete         = 3
	fofSilent        = 0x0004
	fofNoConfirm     = 0x0010
	fofAllowUndo     = 0x0040
	fofNoErrorUI     = 0x0400
	fofNoConfirmMkdr = 0x0200
)

// moveToTrash sends a file or folder to the Recycle Bin, the same way File
// Explorer does, without any window of its own.
func moveToTrash(p string) error {
	from, err := syscall.UTF16FromString(p)
	if err != nil {
		return err
	}
	from = append(from, 0) // the list of paths ends with two zeros
	op := shFileOp{wFunc: foDelete, from: &from[0], flags: fofAllowUndo | fofNoConfirm | fofSilent | fofNoErrorUI | fofNoConfirmMkdr}
	r, _, _ := procSHFileOperation.Call(uintptr(unsafe.Pointer(&op)))
	if r != 0 || op.aborted != 0 {
		return errNoTrash
	}
	return nil
}
