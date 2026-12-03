package main

import (
	"strings"
	"testing"
)

func TestTrayMenu(t *testing.T) {
	a, h := remoteTestApp(t)
	m := a.trayMenu()
	if m.Sharing || m.Items[0].Label != "Not sharing" || hasItem(m, "stop") || !hasItem(m, "open") || !hasItem(m, "quit") {
		t.Fatalf("idle menu: %+v", m)
	}
	body := `{"mode":"files","folder":` + jsonString(t, t.TempDir()) + `}`
	if code, out := panelCall(t, h, "POST", "/api/start", body); code != 200 {
		t.Fatalf("start: %d %v", code, out)
	}
	m = a.trayMenu()
	if !m.Sharing || !strings.HasPrefix(m.Items[0].Label, "Sharing ") || !hasItem(m, "stop") || !hasItem(m, "copy") {
		t.Fatalf("sharing menu: %+v", m)
	}
	a.trayClick("stop")
	if a.cur != nil || a.trayMenu().Sharing {
		t.Fatal("Stop sharing in the tray did not stop")
	}
}

func hasItem(m trayMenu, id string) bool {
	for _, it := range m.Items {
		if it.ID == id {
			return true
		}
	}
	return false
}

func TestTrayHintOnce(t *testing.T) {
	a, h := remoteTestApp(t)
	var shown []string
	a.notes = &notifier{show: func(title, body string) { shown = append(shown, title) }}
	a.windowClosed()
	if len(shown) != 0 {
		t.Fatal("no tray, so nothing to say")
	}
	a.tray = true
	a.windowClosed()
	a.windowClosed()
	if len(shown) != 1 || shown[0] != "Ferry is still running" {
		t.Fatalf("shown: %v", shown)
	}
	// Saving the Settings page keeps it told.
	call(t, h, "/api/prefs", map[string]any{"autoUpdate": true})
	if !a.settings.Prefs.TrayHint {
		t.Fatal("the Settings page forgot that the tray hint was shown")
	}
}

func TestBackgroundLaunch(t *testing.T) {
	if !isBackgroundLaunch([]string{"--background"}) || isBackgroundLaunch([]string{"files", "--background"}) || isBackgroundLaunch(nil) {
		t.Fatal("isBackgroundLaunch")
	}
}
