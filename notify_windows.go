package main

import (
	"runtime"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows notifications use the notification area (Shell_NotifyIcon), which
// Windows 10 and 11 show as a normal notification with Ferry's name and
// icon, needs no cgo, and tells Ferry when it is clicked. The icon is only
// there while a notification is showing.

var (
	shell32            = windows.NewLazySystemDLL("shell32.dll")
	procShellNotify    = shell32.NewProc("Shell_NotifyIconW")
	procRegisterClass  = user32.NewProc("RegisterClassExW")
	procCreateWindowEx = user32.NewProc("CreateWindowExW")
	procDefWindowProc  = user32.NewProc("DefWindowProcW")
	procGetMessage     = user32.NewProc("GetMessageW")
	procDispatchMsg    = user32.NewProc("DispatchMessageW")
)

const (
	nimAdd, nimModify, nimDelete = 0, 1, 2
	nifMessage, nifIcon, nifTip  = 0x1, 0x2, 0x4
	nifInfo                      = 0x10
	niifUser, niifLargeIcon      = 0x4, 0x20
	niifRespectQuietTime         = 0x80
	wmUser                       = 0x400
	wmNote                       = wmUser + 1 // our callback message
	ninBalloonHide               = wmUser + 3
	ninBalloonTimeout            = wmUser + 4
	ninBalloonClick              = wmUser + 5
	wmLButtonUp                  = 0x202
)

type notifyIconData struct {
	Size            uint32
	Wnd             uintptr
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            uintptr
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	Version         uint32 // also the old timeout
	InfoTitle       [64]uint16
	InfoFlags       uint32
	GUID            windows.GUID
	BalloonIcon     uintptr
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type winMsg struct {
	Wnd     uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	X, Y    int32
	Private uint32
}

var note struct {
	once  sync.Once
	mu    sync.Mutex
	hwnd  uintptr
	shown bool
	last  time.Time // when the newest notification went up
	small uintptr
	large uintptr
}

// noteClicked opens the window; the app sets it.
var noteClicked func()

// startNoteWindow makes a hidden window to receive clicks, on a thread of
// its own with its own message loop.
func startNoteWindow() {
	ready := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		var hinst windows.Handle
		windows.GetModuleHandleEx(0, nil, &hinst)
		cls, _ := windows.UTF16PtrFromString("FerryNotify")
		wc := wndClassEx{WndProc: windows.NewCallback(noteWndProc), Instance: uintptr(hinst), ClassName: cls}
		wc.Size = uint32(unsafe.Sizeof(wc))
		procRegisterClass.Call(uintptr(unsafe.Pointer(&wc)))
		const hwndMessage = ^uintptr(2) // (HWND)-3: a window that is never shown
		h, _, _ := procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(cls)), 0, 0, 0, 0, 0, 0, hwndMessage, 0, uintptr(hinst), 0)
		note.mu.Lock()
		note.hwnd = h
		note.mu.Unlock()
		close(ready)
		if h == 0 {
			return
		}
		var m winMsg
		for {
			r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
			procDispatchMsg.Call(uintptr(unsafe.Pointer(&m)))
		}
	}()
	<-ready
	note.small, note.large = loadAppIcon(16), loadAppIcon(0)
}

func noteWndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	if msg == wmNote {
		switch lparam {
		case ninBalloonClick, wmLButtonUp:
			if noteClicked != nil {
				go noteClicked()
			}
			go removeNoteIcon()
		case ninBalloonTimeout, ninBalloonHide:
			go func() {
				// Replacing a notification hides the old one; keep the new one.
				note.mu.Lock()
				recent := time.Since(note.last) < 2*time.Second
				note.mu.Unlock()
				if !recent {
					removeNoteIcon()
				}
			}()
		}
		return 0
	}
	r, _, _ := procDefWindowProc.Call(hwnd, msg, wparam, lparam)
	return r
}

func loadAppIcon(size uintptr) uintptr {
	const imageIcon, lrDefaultSize, lrShared = 1, 0x40, 0x8000
	var hinst windows.Handle
	windows.GetModuleHandleEx(0, nil, &hinst)
	name, _ := windows.UTF16PtrFromString("APP")
	flags := uintptr(lrShared)
	if size == 0 {
		flags |= lrDefaultSize
	}
	h, _, _ := procLoadImage.Call(uintptr(hinst), uintptr(unsafe.Pointer(name)), imageIcon, size, size, flags)
	return h
}

func copyUTF16(dst []uint16, s string) {
	u, _ := windows.UTF16FromString(s)
	if len(u) > len(dst) {
		u = u[:len(dst)]
		u[len(u)-1] = 0
	}
	copy(dst, u)
}

func systemNotify(title, body string) {
	note.once.Do(startNoteWindow)
	note.mu.Lock()
	defer note.mu.Unlock()
	if note.hwnd == 0 {
		return
	}
	d := notifyIconData{Wnd: note.hwnd, ID: 1, CallbackMessage: wmNote, Icon: note.small}
	d.Size = uint32(unsafe.Sizeof(d))
	copyUTF16(d.Tip[:], "Ferry")
	if !note.shown {
		d.Flags = nifMessage | nifIcon | nifTip
		if r, _, _ := procShellNotify.Call(nimAdd, uintptr(unsafe.Pointer(&d))); r == 0 {
			return
		}
		note.shown = true
	}
	d.Flags = nifInfo | nifIcon | nifTip | nifMessage
	d.InfoFlags = niifRespectQuietTime
	if note.large != 0 {
		d.InfoFlags |= niifUser | niifLargeIcon
		d.BalloonIcon = note.large
	}
	copyUTF16(d.InfoTitle[:], title)
	copyUTF16(d.Info[:], body)
	procShellNotify.Call(nimModify, uintptr(unsafe.Pointer(&d)))
	note.last = time.Now()
}

func removeNoteIcon() {
	note.mu.Lock()
	defer note.mu.Unlock()
	if !note.shown {
		return
	}
	d := notifyIconData{Wnd: note.hwnd, ID: 1}
	d.Size = uint32(unsafe.Sizeof(d))
	procShellNotify.Call(nimDelete, uintptr(unsafe.Pointer(&d)))
	note.shown = false
}

// closeNotifications takes the icon away when Ferry quits, so no dead icon
// is left in the notification area.
func closeNotifications() { removeNoteIcon() }
