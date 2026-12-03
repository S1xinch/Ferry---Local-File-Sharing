package main

import (
	_ "embed"
	"runtime"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The tray icon and notifications share one icon in the notification area
// (Shell_NotifyIcon), owned by a hidden window on a thread of its own with
// its own message loop, apart from WebView2. Windows 10 and 11 show its
// balloons as normal notifications with Ferry's name and icon. No cgo.

//go:embed packaging/icons/tray.png
var trayPNG []byte

//go:embed packaging/icons/tray-sharing.png
var traySharingPNG []byte

var (
	shell32              = windows.NewLazySystemDLL("shell32.dll")
	procShellNotify      = shell32.NewProc("Shell_NotifyIconW")
	procRegisterClass    = user32.NewProc("RegisterClassExW")
	procCreateWindowEx   = user32.NewProc("CreateWindowExW")
	procDefWindowProc    = user32.NewProc("DefWindowProcW")
	procGetMessage       = user32.NewProc("GetMessageW")
	procDispatchMsg      = user32.NewProc("DispatchMessageW")
	procCreatePopupMenu  = user32.NewProc("CreatePopupMenu")
	procAppendMenu       = user32.NewProc("AppendMenuW")
	procTrackPopupMenu   = user32.NewProc("TrackPopupMenu")
	procDestroyMenu      = user32.NewProc("DestroyMenu")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	procPostMessage      = user32.NewProc("PostMessageW")
	procCreateIconFromRe = user32.NewProc("CreateIconFromResourceEx")
	procOpenClipboard    = user32.NewProc("OpenClipboard")
	procEmptyClipboard   = user32.NewProc("EmptyClipboard")
	procSetClipboardData = user32.NewProc("SetClipboardData")
	procCloseClipboard   = user32.NewProc("CloseClipboard")
	kernel32             = windows.NewLazySystemDLL("kernel32.dll")
	procGlobalAlloc      = kernel32.NewProc("GlobalAlloc")
	procGlobalLock       = kernel32.NewProc("GlobalLock")
	procGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	procMoveMemory       = kernel32.NewProc("RtlMoveMemory")
)

const (
	nimAdd, nimModify, nimDelete = 0, 1, 2
	nifMessage, nifIcon, nifTip  = 0x1, 0x2, 0x4
	nifInfo                      = 0x10
	niifUser, niifLargeIcon      = 0x4, 0x20
	niifRespectQuietTime         = 0x80
	wmUser                       = 0x400
	wmNote                       = wmUser + 1 // our callback message
	ninBalloonClick              = wmUser + 5
	wmLButtonUp                  = 0x202
	wmRButtonUp                  = 0x205
	wmContextMenu                = 0x7b
	mfString, mfGrayed, mfSep    = 0x0, 0x1, 0x800
	tpmReturnCmd, tpmRightButton = 0x100, 0x2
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

var shell struct {
	once    sync.Once
	mu      sync.Mutex
	hwnd    uintptr
	shown   bool // the icon is in the notification area
	tray    bool // keep it there (the tray menu is on)
	idle    uintptr
	sharing uintptr
	large   uintptr
	menu    trayMenu
	click   func(id string)
}

// noteClicked opens the window; the app sets it.
var noteClicked func()

// shareFolderHook is only used on a Mac; Windows hands folders over with
// --share (see sharemenu_windows.go).
var shareFolderHook func(path string)

// startShellWindow makes the hidden window that owns the icon.
func startShellWindow() {
	ready := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		var hinst windows.Handle
		windows.GetModuleHandleEx(0, nil, &hinst)
		cls, _ := windows.UTF16PtrFromString("FerryTray")
		wc := wndClassEx{WndProc: windows.NewCallback(shellWndProc), Instance: uintptr(hinst), ClassName: cls}
		wc.Size = uint32(unsafe.Sizeof(wc))
		procRegisterClass.Call(uintptr(unsafe.Pointer(&wc)))
		// A plain hidden window rather than a message-only one, so the menu
		// can take the focus and closes when you click elsewhere.
		h, _, _ := procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(cls)), 0, 0, 0, 0, 0, 0, 0, 0, uintptr(hinst), 0)
		shell.mu.Lock()
		shell.hwnd = h
		shell.mu.Unlock()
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
	shell.idle = iconFromPNG(trayPNG)
	shell.sharing = iconFromPNG(traySharingPNG)
	shell.large = loadAppIcon(0)
}

// iconFromPNG makes an icon from PNG bytes, which Windows Vista and later
// accept directly.
func iconFromPNG(b []byte) uintptr {
	h, _, _ := procCreateIconFromRe.Call(uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), 1, 0x30000, 0, 0, 0)
	return h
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

func shellWndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	if msg == wmNote {
		switch lparam {
		case ninBalloonClick, wmLButtonUp:
			if noteClicked != nil {
				go noteClicked()
			}
		case wmRButtonUp, wmContextMenu:
			showTrayMenu(hwnd)
		}
		return 0
	}
	r, _, _ := procDefWindowProc.Call(hwnd, msg, wparam, lparam)
	return r
}

// showTrayMenu runs on the icon's own thread, as Windows requires.
func showTrayMenu(hwnd uintptr) {
	shell.mu.Lock()
	m, click := shell.menu, shell.click
	shell.mu.Unlock()
	if click == nil {
		return
	}
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)
	ids := []string{""}
	for _, it := range m.Items {
		if it.ID == "-" {
			procAppendMenu.Call(menu, mfSep, 0, 0)
			continue
		}
		flags := uintptr(mfString)
		if it.ID == "" {
			flags |= mfGrayed // the status line
		}
		text, _ := windows.UTF16PtrFromString(it.Label)
		procAppendMenu.Call(menu, flags, uintptr(len(ids)), uintptr(unsafe.Pointer(text)))
		ids = append(ids, it.ID)
	}
	var pt struct{ X, Y int32 }
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetFg.Call(hwnd)
	cmd, _, _ := procTrackPopupMenu.Call(menu, tpmReturnCmd|tpmRightButton, uintptr(pt.X), uintptr(pt.Y), 0, hwnd, 0)
	procPostMessage.Call(hwnd, 0, 0, 0) // so the menu closes properly next time
	if cmd > 0 && int(cmd) < len(ids) && ids[cmd] != "" {
		go click(ids[cmd])
	}
}

func copyUTF16(dst []uint16, s string) {
	u, _ := windows.UTF16FromString(s)
	if len(u) > len(dst) {
		u = u[:len(dst)]
		u[len(u)-1] = 0
	}
	copy(dst, u)
}

func (d *notifyIconData) init() {
	d.Wnd, d.ID, d.CallbackMessage = shell.hwnd, 1, wmNote
	d.Size = uint32(unsafe.Sizeof(*d))
}

// showIconLocked puts the icon in the notification area if it is not there.
func showIconLocked() bool {
	if shell.hwnd == 0 {
		return false
	}
	if shell.shown {
		return true
	}
	var d notifyIconData
	d.init()
	d.Flags = nifMessage | nifIcon | nifTip
	d.Icon = shell.idle
	if shell.menu.Sharing {
		d.Icon = shell.sharing
	}
	copyUTF16(d.Tip[:], shell.menu.Tip)
	r, _, _ := procShellNotify.Call(nimAdd, uintptr(unsafe.Pointer(&d)))
	shell.shown = r != 0
	return shell.shown
}

// trayStart puts Ferry's icon in the notification area, with its menu.
func trayStart(click func(id string)) bool {
	shell.once.Do(startShellWindow)
	shell.mu.Lock()
	defer shell.mu.Unlock()
	shell.click, shell.tray = click, true
	shell.menu.Tip = "Ferry"
	return showIconLocked()
}

// trayUpdate changes the menu, the tooltip and, while sharing, the icon.
func trayUpdate(m trayMenu) {
	shell.mu.Lock()
	defer shell.mu.Unlock()
	changed := m.Sharing != shell.menu.Sharing || m.Tip != shell.menu.Tip
	shell.menu = m
	if !changed || !shell.shown {
		return
	}
	var d notifyIconData
	d.init()
	d.Flags = nifIcon | nifTip
	d.Icon = shell.idle
	if m.Sharing {
		d.Icon = shell.sharing
	}
	copyUTF16(d.Tip[:], m.Tip)
	procShellNotify.Call(nimModify, uintptr(unsafe.Pointer(&d)))
}

func systemNotify(title, body string) {
	shell.once.Do(startShellWindow)
	shell.mu.Lock()
	defer shell.mu.Unlock()
	if !showIconLocked() {
		return
	}
	var d notifyIconData
	d.init()
	d.Flags = nifInfo
	d.InfoFlags = niifRespectQuietTime
	if shell.large != 0 {
		d.InfoFlags |= niifUser | niifLargeIcon
		d.BalloonIcon = shell.large
	}
	copyUTF16(d.InfoTitle[:], title)
	copyUTF16(d.Info[:], body)
	procShellNotify.Call(nimModify, uintptr(unsafe.Pointer(&d)))
}

// closeNotifications takes the icon away when Ferry quits, so no dead icon
// is left in the notification area.
func closeNotifications() {
	shell.mu.Lock()
	defer shell.mu.Unlock()
	if !shell.shown {
		return
	}
	var d notifyIconData
	d.init()
	procShellNotify.Call(nimDelete, uintptr(unsafe.Pointer(&d)))
	shell.shown = false
}

// copyToClipboard puts text on the clipboard, for Copy link in the tray.
func copyToClipboard(text string) bool {
	const gmemMoveable, cfUnicodeText = 0x2, 13
	u, err := windows.UTF16FromString(text)
	if err != nil {
		return false
	}
	shell.mu.Lock()
	hwnd := shell.hwnd
	shell.mu.Unlock()
	if r, _, _ := procOpenClipboard.Call(hwnd); r == 0 {
		return false
	}
	defer procCloseClipboard.Call()
	procEmptyClipboard.Call()
	size := uintptr(len(u) * 2)
	h, _, _ := procGlobalAlloc.Call(gmemMoveable, size)
	if h == 0 {
		return false
	}
	p, _, _ := procGlobalLock.Call(h)
	if p == 0 {
		return false
	}
	procMoveMemory.Call(p, uintptr(unsafe.Pointer(&u[0])), size)
	procGlobalUnlock.Call(h)
	r, _, _ := procSetClipboardData.Call(cfUnicodeText, h)
	return r != 0
}
