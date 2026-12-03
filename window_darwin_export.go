//go:build darwin && cgo

package main

import "C"

// ferryQuitRequested is called from the Mac menu (Cmd+Q). It is in its own
// file because cgo does not allow exports next to C definitions.
//
//export ferryQuitRequested
func ferryQuitRequested() {
	if quitHook != nil {
		go quitHook()
	}
}

// ferryNoteClicked is called when a notification is clicked.
//
//export ferryNoteClicked
func ferryNoteClicked() {
	if noteClicked != nil {
		go noteClicked()
	}
}

// ferryTrayClicked is called when an item in the menu bar menu is chosen.
//
//export ferryTrayClicked
func ferryTrayClicked(id *C.char) {
	if trayClickHook != nil {
		go trayClickHook(C.GoString(id))
	}
}
