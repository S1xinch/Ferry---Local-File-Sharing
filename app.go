package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	qrcode "github.com/skip2/go-qrcode"
)

// The app window is a page served only to this computer, on a fixed port so
// opening the app a second time finds the one already running.
const (
	panelPort   = 47615
	panelCookie = "ferry_panel"
	idleQuit    = 3 * time.Minute // quit when nothing is shared and no window is open
)

type settings struct {
	Mode         string `json:"mode"`
	Folder       string `json:"folder"`
	Target       int    `json:"target"`
	Uploads      bool   `json:"uploads"`
	DropOnly     bool   `json:"dropOnly"`  // visitors can only upload, not see the folder
	StopAfter    int    `json:"stopAfter"` // minutes until sharing stops by itself, 0 for never
	Limit        int    `json:"limit"`     // speed limit in MB per second, 0 for none
	Internet     bool   `json:"internet"`
	KeepPIN      bool   `json:"keepPin"`      // reuse the same PIN when sharing starts again
	PIN          string `json:"pin"`          // saved only while KeepPIN is on
	Server       string `json:"server"`       // receive mode: the other computer's address
	MirrorFolder string `json:"mirrorFolder"` // receive mode: the folder kept up to date
	Prefs        prefs  `json:"prefs"`        // set on the Settings page
}

// prefs are the choices on the Settings page. They are kept when sharing
// starts, unlike the rest of settings which come from the sharing form.
type prefs struct {
	AutoUpdate bool `json:"autoUpdate"` // check for updates on open and every few hours
	Hidden     bool `json:"hidden"`     // do not answer "who is sharing?" on the Wi-Fi
	Port       int  `json:"port"`       // port to share on, 0 for automatic
	// KeepRemoved keeps files receive mode moved aside for good, instead of
	// clearing them out after 30 days.
	KeepRemoved bool `json:"keepRemoved"`
	OpenAtLogin bool `json:"openAtLogin"` // open Ferry when this user signs in
	Transfers   int  `json:"transfers"`   // Transfer files: how many at once, 0 for the default (2)
	// Quiet lists the kinds of desktop notification switched off, like
	// "uploads" (see notify.go). All are on by default.
	Quiet map[string]bool `json:"quiet,omitempty"`
	// Language for the window: a code from lang/, or "" for the computer's.
	Language string `json:"language,omitempty"`
	TrayHint bool   `json:"trayHint,omitempty"` // told once that closing the window keeps Ferry in the tray
	// HideShareMenu takes "Share with Ferry" off the right-click menu of
	// folders (Windows). It is there unless switched off.
	HideShareMenu bool `json:"hideShareMenu,omitempty"`
}

// startRequest is what the app window sends with Start. The receive PIN is
// used once to log in and is never saved.
type startRequest struct {
	settings
	ReceivePIN string `json:"receivePin"`
}

type app struct {
	token string
	port  int
	dir   string
	quit  chan struct{}
	once  sync.Once

	mu       sync.Mutex
	cur      *share
	stopped  string // why the last share stopped by itself, shown until the next one
	lastSeen time.Time
	settings settings
	update   updateState
	mir      *mirror // set while receiving from another computer
	staged   *stagedUpdate
	relaunch string        // set when an update is installed; started after this copy closes
	tray     bool          // a tray or menu bar icon keeps Ferry running with no window
	sysLang  string        // the computer's languages, as the window's browser reports them
	offer    *shareOffer   // the last folder from "Share with Ferry"
	notes    *notifier     // desktop notifications; nil in tests
	show     chan struct{} // asks the native window to open again, nil without one

	hubOnce    sync.Once
	hub        *remoteHub                                        // the Transfer files page, see remote()
	dialRemote func(remoteConfig, *trustStore) (remoteFS, error) // tests swap this out
}

func configDir() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = os.TempDir()
	}
	return filepath.Join(d, "ferry")
}

// runApp opens the app window, or with background only the tray icon (at
// sign-in). If an update was installed, it returns the program to start
// once this copy has closed.
func runApp(l launch) (string, error) {
	dir := configDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	tokenFile := filepath.Join(dir, "panel-token")

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", panelPort))
	if err != nil {
		// Already running: just show its window again.
		if tok, e := os.ReadFile(tokenFile); e == nil && panelAlive(panelPort) {
			t := strings.TrimSpace(string(tok))
			if askToShow(panelPort, t, l.share) {
				return "", nil
			}
			return "", openWindow(panelURL(panelPort, t)) // an older copy without /api/show
		}
		if ln, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
			return "", err
		}
	}

	a := &app{
		token:    randomHex(24),
		port:     ln.Addr().(*net.TCPAddr).Port,
		dir:      dir,
		quit:     make(chan struct{}),
		lastSeen: time.Now(),
		settings: settings{Mode: "files", Target: 3000, Uploads: true, Prefs: prefs{AutoUpdate: true}},
	}
	a.loadSettings()
	a.notes = &notifier{show: systemNotify, quiet: a.quietNote, lang: a.lang}
	noteClicked = a.showWindow
	defer closeNotifications()
	startProblemLog(dir)
	defer stopProblemLog()
	logf("Ferry %s opened", version)
	if a.settings.Prefs.OpenAtLogin && version != "dev" {
		setOpenAtLogin(true) // keeps the entry pointing at this copy if Ferry was moved
	}
	if version != "dev" {
		// Also refreshed each time, for a moved copy or a new language.
		if err := setShareMenu(!a.settings.Prefs.HideShareMenu, tr(a.lang(), "Share with Ferry")); err != nil {
			logf("Could not update the right-click menu: %v", err)
		}
	}
	cleanupUpdateLeftovers()
	if err := os.WriteFile(tokenFile, []byte(a.token), 0o600); err != nil {
		return "", err
	}
	defer os.Remove(tokenFile)

	srv := &http.Server{Handler: a.routes(), ReadHeaderTimeout: 10 * time.Second}
	go srv.Serve(ln)
	defer srv.Close()

	url := panelURL(a.port, a.token)
	a.show = make(chan struct{}, 1)
	// With a tray icon Ferry stays running after its window closes, and can
	// start with no window at all.
	a.tray = a.startTray()
	hidden := l.background && a.tray
	if l.share != "" {
		a.offerShare(l.share)
	}
	go a.idleWatch()
	go a.updateLoop()
	// A window of Ferry's own, so the taskbar and Dock show Ferry. Without
	// one (Linux, or no WebView2), fall back to a Chrome or Edge app window.
	if !nativeWindow(url, windowHooks{show: a.show, quit: a.quit, onQuit: a.stopApp, onClose: a.windowClosed, hidden: hidden}) {
		a.mu.Lock()
		a.show = nil
		a.mu.Unlock()
		if !hidden {
			if err := openWindow(url); err != nil {
				return "", fmt.Errorf("could not open your browser: %w", err)
			}
		}
		<-a.quit
	}

	a.mu.Lock()
	if a.cur != nil {
		a.cur.stop()
	}
	relaunch := a.relaunch
	if a.mir != nil {
		a.mir.stop()
	}
	a.mu.Unlock()
	a.remoteDisconnect(nil)
	// The deferred cleanup (port, token file) runs before main starts the new copy.
	return relaunch, nil
}

func panelURL(port int, token string) string {
	return fmt.Sprintf("http://127.0.0.1:%d/?k=%s", port, token)
}

func panelAlive(port int) bool {
	c := http.Client{Timeout: time.Second}
	resp, err := c.Get(fmt.Sprintf("http://127.0.0.1:%d/api/ping", port))
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 16))
	return string(b) == "ferry"
}

func (a *app) idleWatch() {
	for range time.Tick(10 * time.Second) {
		a.mu.Lock()
		idle := !a.tray && a.cur == nil && a.mir == nil && time.Since(a.lastSeen) > idleQuit
		a.mu.Unlock()
		if idle && a.remote().queue.busy() {
			idle = false // keep going until transfers finish
		}
		if idle {
			a.stopApp()
			return
		}
	}
}

func (a *app) stopApp() { a.once.Do(func() { close(a.quit) }) }

// showWindow brings the app window back when Ferry is opened a second time.
func (a *app) showWindow() {
	a.mu.Lock()
	ch := a.show
	a.mu.Unlock()
	if ch == nil {
		openWindow(panelURL(a.port, a.token))
		return
	}
	select {
	case ch <- struct{}{}:
	default: // already asked
	}
}

// askToShow asks the copy already running to show its window.
func askToShow(port int, token, share string) bool {
	c := http.Client{Timeout: 2 * time.Second}
	u := fmt.Sprintf("http://127.0.0.1:%d/api/show?k=%s", port, url.QueryEscape(token))
	if share != "" {
		u += "&share=" + url.QueryEscape(share)
	}
	resp, err := c.Get(u)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// openLink opens a link from the window, like the release notes, in the
// person's own browser instead of inside the app window.
func (a *app) openLink(r *http.Request) (any, error) {
	var in struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<12)).Decode(&in); err != nil {
		return nil, errors.New("bad request")
	}
	if !strings.HasPrefix(in.URL, "https://") {
		return nil, errors.New("only web links can be opened")
	}
	return map[string]bool{"ok": true}, openBrowser(in.URL)
}

func (a *app) loadSettings() {
	b, err := os.ReadFile(filepath.Join(a.dir, "settings.json"))
	if err == nil {
		json.Unmarshal(b, &a.settings)
	}
}

func (a *app) saveSettings() {
	b, _ := json.MarshalIndent(a.settings, "", "  ")
	os.WriteFile(filepath.Join(a.dir, "settings.json"), b, 0o600)
}

func (a *app) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/ping", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ferry") })
	mux.HandleFunc("GET /{$}", a.page)
	mux.HandleFunc("GET /api/show", func(w http.ResponseWriter, r *http.Request) {
		if !equal(r.URL.Query().Get("k"), a.token) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		if f := r.URL.Query().Get("share"); f != "" {
			a.offerShare(f)
		}
		a.showWindow()
		io.WriteString(w, "ok")
	})
	mux.HandleFunc("POST /api/open", a.api(a.openLink))
	mux.HandleFunc("POST /api/offer/seen", a.api(a.offerSeen))
	mux.HandleFunc("GET /api/state", a.api(a.state))
	mux.HandleFunc("POST /api/pick", a.api(a.pick))
	mux.HandleFunc("POST /api/start", a.api(a.start))
	mux.HandleFunc("POST /api/stop", a.api(a.stop))
	mux.HandleFunc("POST /api/text", a.api(a.sendText))
	mux.HandleFunc("POST /api/text/clear", a.api(a.clearTexts))
	mux.HandleFunc("POST /api/mirror/stop", a.api(a.stopMirror))
	mux.HandleFunc("POST /api/mirror/removed", a.api(a.removedList))
	mux.HandleFunc("POST /api/mirror/restore", a.api(a.removedRestore))
	mux.HandleFunc("POST /api/discover", a.api(a.discover))
	mux.HandleFunc("POST /api/quit", a.api(a.quitHandler))
	mux.HandleFunc("POST /api/update", a.api(a.updateNow))
	mux.HandleFunc("POST /api/update/check", a.api(a.checkNow))
	mux.HandleFunc("POST /api/prefs", a.api(a.savePrefs))
	mux.HandleFunc("POST /api/details", a.api(a.details))
	mux.HandleFunc("POST /api/remote/connect", a.api(a.remoteConnect))
	mux.HandleFunc("POST /api/remote/disconnect", a.api(a.remoteDisconnect))
	mux.HandleFunc("POST /api/remote/list", a.api(a.remoteList))
	mux.HandleFunc("POST /api/remote/mkdir", a.api(a.remoteMkdir))
	mux.HandleFunc("POST /api/remote/rename", a.api(a.remoteRename))
	mux.HandleFunc("POST /api/remote/delete", a.api(a.remoteDelete))
	mux.HandleFunc("POST /api/remote/forget", a.api(a.remoteForget))
	mux.HandleFunc("POST /api/remote/untrust", a.api(a.untrust))
	mux.HandleFunc("POST /api/local/list", a.api(a.localList))
	mux.HandleFunc("POST /api/local/mkdir", a.api(a.localMkdir))
	mux.HandleFunc("POST /api/local/rename", a.api(a.localRename))
	mux.HandleFunc("POST /api/local/delete", a.api(a.localDelete))
	mux.HandleFunc("POST /api/transfer", a.api(a.remoteTransfer))
	mux.HandleFunc("POST /api/transfer/cancel", a.api(a.transferCancel))
	mux.HandleFunc("POST /api/transfer/resume", a.api(a.transferResume))
	mux.HandleFunc("POST /api/transfer/clear", a.api(a.transferClear))
	return a.guard(mux)
}

// guard only answers requests addressed to this computer by name, so other
// websites cannot reach the app window through tricks with DNS.
func (a *app) guard(next http.Handler) http.Handler {
	ok := map[string]bool{
		fmt.Sprintf("127.0.0.1:%d", a.port): true,
		fmt.Sprintf("localhost:%d", a.port): true,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !ok[r.Host] {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func (a *app) hasCookie(r *http.Request) bool {
	c, err := r.Cookie(panelCookie)
	return err == nil && equal(c.Value, a.token)
}

func (a *app) page(w http.ResponseWriter, r *http.Request) {
	if k := r.URL.Query().Get("k"); k != "" {
		if equal(k, a.token) {
			http.SetCookie(w, &http.Cookie{Name: panelCookie, Value: a.token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
		}
		// The app was just opened: play the intro once.
		http.Redirect(w, r, "/?intro=1", http.StatusSeeOther)
		return
	}
	if !a.hasCookie(r) {
		w.WriteHeader(http.StatusForbidden)
		render(w, r, "panel-locked", nil)
		return
	}
	lang := a.windowLang(r)
	renderIn(w, lang, "panel", struct {
		Version   string
		Languages []map[string]string
		ShareMenu bool // the right-click menu switch (Windows)
		Mac       bool
	}{version, languagesView(), hasShareMenu, runtime.GOOS == "darwin"})
}

type apiFunc func(r *http.Request) (any, error)

// api checks the request came from the app window and returns JSON.
// The custom header cannot be sent by other websites without permission.
func (a *app) api(fn apiFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !a.hasCookie(r) || r.Header.Get("X-Ferry") != "1" {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		a.mu.Lock()
		a.lastSeen = time.Now()
		a.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		out, err := fn(r)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(out)
	}
}

type link struct {
	Label string `json:"label"`
	URL   string `json:"url"`
	QR    string `json:"qr"`
}

type state struct {
	Running        bool          `json:"running"`
	Settings       settings      `json:"settings"`
	What           string        `json:"what"`
	PIN            string        `json:"pin"`
	Links          []link        `json:"links"`
	InternetStatus string        `json:"internetStatus"`
	Activity       []string      `json:"activity"`
	Visitors       []visitorView `json:"visitors"`
	Texts          []textMsg     `json:"texts"`
	EndsIn         int           `json:"endsIn"`  // seconds until sharing stops by itself, 0 if it does not
	EndsAt         string        `json:"endsAt"`  // "15:42"
	Stopped        string        `json:"stopped"` // why the last share stopped by itself
	Update         updateState   `json:"update"`
	Mirror         *mirrorStatus `json:"mirror,omitempty"`
	Remote         remoteState   `json:"remote"`
	Offer          *shareOffer   `json:"offer,omitempty"` // a folder from "Share with Ferry", to confirm
}

func qrDataURL(text string) string {
	png, err := qrcode.Encode(text, qrcode.Medium, 320)
	if err != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
}

func (a *app) state(r *http.Request) (any, error) {
	if r.URL.Query().Get("focus") == "1" {
		a.notes.focused()
	}
	a.mu.Lock()
	s, st := a.cur, state{Settings: a.settings, Activity: recentActivity(30), Update: a.update, Stopped: a.stopped, Offer: a.offer}
	a.mu.Unlock()
	st.Remote = a.remote().state()
	a.mu.Lock()
	if a.mir != nil {
		snap := a.mir.snapshot()
		st.Mirror = &snap
	}
	a.mu.Unlock()
	if s == nil {
		return st, nil
	}
	st.Running, st.What, st.PIN = true, s.what, s.cfg.pin
	st.Visitors, st.Texts = s.visitors.list(time.Now()), s.texts.all()
	if !s.ends.IsZero() {
		st.EndsIn, st.EndsAt = max(1, int(time.Until(s.ends).Seconds())+1), s.ends.Format("15:04")
	}
	for _, u := range s.lanURLs() {
		st.Links = append(st.Links, link{Label: phrase("Same Wi-Fi"), URL: u, QR: qrDataURL(s.withToken(u))})
	}
	if s.cfg.internet {
		u, msg := s.tunnel()
		if u != "" {
			st.Links = append(st.Links, link{Label: phrase("Anywhere"), URL: u, QR: qrDataURL(s.withToken(u))})
		}
		st.InternetStatus = msg
	}
	return st, nil
}

func (a *app) pick(r *http.Request) (any, error) {
	p, err := pickFolder()
	if err != nil {
		return nil, err
	}
	return map[string]string{"folder": p}, nil
}

func (a *app) start(r *http.Request) (any, error) {
	var req startRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		return nil, errors.New("bad request")
	}
	in := req.settings
	in.Folder = strings.Trim(strings.TrimSpace(in.Folder), `"'`)
	in.MirrorFolder = strings.Trim(strings.TrimSpace(in.MirrorFolder), `"'`)
	in.Server = strings.TrimSpace(in.Server)
	if in.Mode == "receive" {
		return a.startReceive(in, strings.TrimSpace(req.ReceivePIN))
	}
	if in.StopAfter < 0 || in.StopAfter > 7*24*60 {
		return nil, errors.New("choose when sharing should stop by itself")
	}
	if in.Limit < 0 || in.Limit > 1000 {
		return nil, errors.New("choose a speed limit")
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cur != nil {
		return nil, errors.New("already sharing")
	}
	// Keep the receive settings and the Settings page choices when sharing.
	in.Server, in.MirrorFolder, in.PIN, in.Prefs = a.settings.Server, a.settings.MirrorFolder, "", a.settings.Prefs
	cfg := config{mode: in.Mode, internet: in.Internet, readOnly: !in.Uploads && !in.DropOnly,
		port: in.Prefs.Port, hidden: in.Prefs.Hidden, stopAfter: time.Duration(in.StopAfter) * time.Minute,
		limit: int64(in.Limit) << 20, notify: a.notes.note}
	switch in.Mode {
	case "files":
		if in.Folder == "" {
			return nil, errors.New("choose a folder to share first")
		}
		cfg.folder, cfg.dropOnly = in.Folder, in.DropOnly
		if in.KeepPIN && a.settings.PIN != "" {
			cfg.pin = a.settings.PIN
		}
	case "site":
		if in.Target == a.port {
			return nil, errors.New("that port is Ferry itself, pick your website's port")
		}
		cfg.target = in.Target
	default:
		return nil, errors.New("choose what to share")
	}
	s, err := startShare(cfg)
	if err != nil {
		return nil, err
	}
	if in.KeepPIN {
		in.PIN = s.cfg.pin
	}
	a.cur, a.settings, a.stopped = s, in, ""
	a.saveSettings()
	if in.Internet {
		go s.startInternet()
	}
	if cfg.stopAfter > 0 {
		go a.stopWhenDue(s)
	}
	return map[string]bool{"ok": true}, nil
}

// stopWhenDue stops a share at the time chosen for it, unless it was
// stopped before then.
func (a *app) stopWhenDue(s *share) {
	select {
	case <-s.expired:
	case <-s.ctx.Done():
		return
	}
	a.mu.Lock()
	if a.cur != s {
		a.mu.Unlock()
		return
	}
	a.cur = nil
	a.stopped = "Sharing stopped by itself at " + time.Now().Format("15:04") + ", as you chose."
	a.mu.Unlock()
	s.stop()
}

// sendText shows a text to visitors of the folder being shared.
func (a *app) sendText(r *http.Request) (any, error) {
	var in struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&in); err != nil {
		return nil, errors.New("bad request")
	}
	a.mu.Lock()
	s := a.cur
	a.mu.Unlock()
	if s == nil || s.cfg.mode != "files" {
		return nil, errors.New("start sharing a folder first")
	}
	if err := s.texts.add("", true, in.Text); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, nil
}

func (a *app) clearTexts(r *http.Request) (any, error) {
	a.mu.Lock()
	s := a.cur
	a.mu.Unlock()
	if s != nil {
		s.texts.clear()
	}
	return map[string]bool{"ok": true}, nil
}

// startReceive logs in to another computer and starts keeping the folder up to date.
func (a *app) startReceive(in settings, pin string) (any, error) {
	if in.Server == "" {
		return nil, errors.New("type the address of the other computer first")
	}
	if pin == "" {
		return nil, errors.New("type the PIN shown on the other computer")
	}
	if in.MirrorFolder == "" {
		return nil, errors.New("choose the folder to keep up to date")
	}
	if err := os.MkdirAll(in.MirrorFolder, 0o755); err != nil {
		return nil, fmt.Errorf("cannot use that folder: %w", err)
	}
	m := newMirror(in.Server, pin, in.MirrorFolder)
	m.keep = func() bool { a.mu.Lock(); defer a.mu.Unlock(); return a.settings.Prefs.KeepRemoved }
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := m.login(ctx); err != nil {
		return nil, err
	}

	a.mu.Lock()
	if a.mir != nil {
		a.mir.stop()
	}
	a.mir = m
	a.settings.Mode, a.settings.Server, a.settings.MirrorFolder = "receive", in.Server, in.MirrorFolder
	a.saveSettings()
	a.mu.Unlock()
	m.start()
	return map[string]bool{"ok": true}, nil
}

func (a *app) stopMirror(r *http.Request) (any, error) {
	a.mu.Lock()
	m := a.mir
	a.mir = nil
	a.mu.Unlock()
	if m != nil {
		m.stop()
	}
	return map[string]bool{"ok": true}, nil
}

func (a *app) stop(r *http.Request) (any, error) {
	a.mu.Lock()
	s := a.cur
	a.cur, a.stopped = nil, ""
	a.mu.Unlock()
	if s != nil {
		s.stop()
	}
	return map[string]bool{"ok": true}, nil
}

func (a *app) quitHandler(r *http.Request) (any, error) {
	go func() {
		time.Sleep(200 * time.Millisecond)
		a.stopApp()
	}()
	return map[string]bool{"ok": true}, nil
}

// savePrefs stores the Settings page. A new port is used the next time
// sharing starts.
func (a *app) savePrefs(r *http.Request) (any, error) {
	var p prefs
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<12)).Decode(&p); err != nil {
		return nil, errors.New("bad request")
	}
	if p.Port != 0 && (p.Port < 1024 || p.Port > 65535) {
		return nil, errors.New("the port must be between 1024 and 65535, or empty for automatic")
	}
	for k := range p.Quiet {
		if k != noteUploads && k != noteTexts && k != noteTransfers && k != noteUpdate {
			delete(p.Quiet, k)
		}
	}
	if p.Language != "" {
		loadLangs()
		if langs[p.Language] == nil {
			return nil, errors.New("choose a language from the list")
		}
	}
	if p.Transfers < 0 || p.Transfers > maxParallel {
		return nil, errors.New("choose 1, 2 or 3 transfers at the same time")
	}
	if p.Port != 0 && p.Port == a.port {
		return nil, errors.New("that port is used by Ferry itself, pick another one")
	}
	a.mu.Lock()
	changed := p.OpenAtLogin != a.settings.Prefs.OpenAtLogin
	menuChanged := p.HideShareMenu != a.settings.Prefs.HideShareMenu || p.Language != a.settings.Prefs.Language
	a.mu.Unlock()
	if menuChanged {
		if err := setShareMenu(!p.HideShareMenu, tr(pickLang(p.Language, a.sysLangNow()), "Share with Ferry")); err != nil {
			logf("Could not change the right-click menu: %v", err)
			return nil, errors.New("this computer did not let Ferry change the right-click menu")
		}
	}
	if changed {
		if err := setOpenAtLogin(p.OpenAtLogin); err != nil {
			logf("Could not change opening at sign-in: %v", err)
			return nil, errors.New("this computer did not let Ferry change what opens at sign-in")
		}
	}
	a.mu.Lock()
	p.TrayHint = a.settings.Prefs.TrayHint // not on the Settings page
	a.settings.Prefs = p
	a.saveSettings()
	a.mu.Unlock()
	return map[string]bool{"ok": true}, nil
}

// quietNote is true when Settings switched that kind of notification off.
func (a *app) quietNote(kind string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settings.Prefs.Quiet[kind]
}

// windowLang is the language of the app window: the one picked in Settings,
// or else the computer's, which the window's browser sends with each page.
// It is remembered for the texts Ferry makes itself, like notifications.
func (a *app) windowLang(r *http.Request) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if al := acceptLang(r); al != "" {
		a.sysLang = al
	}
	return pickLang(a.settings.Prefs.Language, a.sysLang)
}

// lang is the window's language for text made outside a request.
func (a *app) lang() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return pickLang(a.settings.Prefs.Language, a.sysLang)
}

// windowHooks is what the native window needs from the app.
type windowHooks struct {
	show, quit <-chan struct{}
	onQuit     func() // Cmd+Q and the Quit menu on Mac
	onClose    func() // the window was closed, Ferry keeps running
	hidden     bool   // start with no window, just the tray icon
}

// windowClosed tells the person, once, where Ferry went (Windows; the Mac
// keeps apps running after their window closes anyway).
func (a *app) windowClosed() {
	if !a.tray {
		return
	}
	a.mu.Lock()
	told := a.settings.Prefs.TrayHint
	a.settings.Prefs.TrayHint = true
	if !told {
		a.saveSettings()
	}
	a.mu.Unlock()
	if !told {
		L := a.lang()
		a.notes.now(tr(L, "Ferry is still running"), tr(L, "Click the Ferry icon in the corner of the taskbar to open it again, or right-click it to quit."))
	}
}

// shareOffer is a folder someone chose "Share with Ferry" on. The window
// shows it ready to share and asks first, so a stray click never shares
// anything. ID tells the window a new offer from an old one.
type shareOffer struct {
	ID     int    `json:"id"`
	Folder string `json:"folder"`
}

func (a *app) offerShare(folder string) {
	if fi, err := os.Stat(folder); err != nil || !fi.IsDir() {
		logf("Share with Ferry: %s is not a folder", folder)
		return
	}
	a.mu.Lock()
	id := 1
	if a.offer != nil {
		id = a.offer.ID + 1
	}
	a.offer = &shareOffer{ID: id, Folder: folder}
	a.mu.Unlock()
}

// offerSeen is the window saying it has shown the offer, so it is not
// shown again when the window reloads.
func (a *app) offerSeen(r *http.Request) (any, error) {
	var in struct {
		ID int `json:"id"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<10)).Decode(&in); err != nil {
		return nil, errors.New("bad request")
	}
	a.mu.Lock()
	if a.offer != nil && a.offer.ID == in.ID {
		a.offer = nil
	}
	a.mu.Unlock()
	return map[string]bool{"ok": true}, nil
}

func (a *app) sysLangNow() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sysLang
}
