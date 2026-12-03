package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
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

func TestAppLaunch(t *testing.T) {
	cases := []struct {
		args []string
		app  bool
		want launch
	}{
		{nil, true, launch{}},
		{[]string{"-psn_0_123"}, true, launch{}},
		{[]string{"--background"}, true, launch{background: true}},
		{[]string{"--share", "/tmp/x"}, true, launch{share: "/tmp/x"}},
		{[]string{"files", "/tmp/x"}, false, launch{}},
		{[]string{"--share"}, false, launch{}},
	}
	for _, c := range cases {
		got, ok := appLaunch(c.args)
		if ok != c.app || got != c.want {
			t.Errorf("appLaunch(%q) = %+v, %v", c.args, got, ok)
		}
	}
}

func TestShareWithFerry(t *testing.T) {
	a, h := remoteTestApp(t)
	dir := t.TempDir()
	// Another launch hands the folder over through /api/show.
	code, _ := panelGet(t, h, "/api/show?k=secret&share="+url.QueryEscape(dir))
	if code != 200 {
		t.Fatalf("show: %d", code)
	}
	st := getState(t, h)
	if st.Offer == nil || st.Offer.Folder != dir {
		t.Fatalf("offer: %+v", st.Offer)
	}
	// Once the window has shown it, it is not shown again.
	call(t, h, "/api/offer/seen", map[string]any{"id": st.Offer.ID})
	if getState(t, h).Offer != nil {
		t.Fatal("offer still there after the window saw it")
	}
	// Something that is not a folder is ignored, and the wrong key does nothing.
	a.offerShare(filepath.Join(dir, "missing"))
	if code, _ := panelGet(t, h, "/api/show?k=wrong&share="+url.QueryEscape(dir)); code != 403 || getState(t, h).Offer != nil {
		t.Fatalf("bad offers were taken: %d", code)
	}
}

func panelGet(t *testing.T, h http.Handler, path string) (int, string) {
	t.Helper()
	req := httptest.NewRequest("GET", "http://127.0.0.1:47615"+path, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func getState(t *testing.T, h http.Handler) state {
	t.Helper()
	req := httptest.NewRequest("GET", "http://127.0.0.1:47615/api/state", nil)
	req.Header.Set("X-Ferry", "1")
	req.AddCookie(&http.Cookie{Name: panelCookie, Value: "secret"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var st state
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatalf("state: %v %s", err, rec.Body.String())
	}
	return st
}
