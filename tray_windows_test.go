package main

import (
	"testing"
	"unsafe"
)

// The notification area needs the exact Windows layout of NOTIFYICONDATAW.
func TestNotifyIconDataSize(t *testing.T) {
	want := uintptr(976) // 64-bit Windows
	if unsafe.Sizeof(uintptr(0)) == 4 {
		want = 956
	}
	if got := unsafe.Sizeof(notifyIconData{}); got != want {
		t.Fatalf("NOTIFYICONDATAW is %d bytes, Windows expects %d", got, want)
	}
	if got := unsafe.Sizeof(wndClassEx{}); got != 80 && unsafe.Sizeof(uintptr(0)) == 8 {
		t.Fatalf("WNDCLASSEXW is %d bytes, Windows expects 80", got)
	}
}
