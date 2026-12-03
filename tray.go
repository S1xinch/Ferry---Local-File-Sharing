package main

import "time"

// The tray icon (Windows) or menu bar icon (Mac) keeps Ferry at hand while
// its window is closed: what it is doing, Copy link, Stop sharing, Open
// Ferry and Quit. The menu is rebuilt from the app's state every couple of
// seconds; the platform files draw it (tray_windows.go, tray_darwin.go).

type trayItem struct {
	ID    string // "" for the status line, "-" for a separator
	Label string
}

type trayMenu struct {
	Tip     string // hover text
	Sharing bool   // the icon changes shape while sharing or receiving
	Items   []trayItem
}

func (a *app) trayMenu() trayMenu {
	L := a.lang()
	a.mu.Lock()
	s, mir := a.cur, a.mir
	a.mu.Unlock()
	status := tr(L, "Not sharing")
	m := trayMenu{Sharing: s != nil || mir != nil}
	switch {
	case s != nil:
		status = tr(L, "Sharing {name}", "name", s.what)
		if s.cfg.mode == "site" {
			status = tr(L, "Sharing a website")
		}
	case mir != nil:
		status = tr(L, "Receiving")
	}
	m.Tip = "Ferry: " + status
	m.Items = append(m.Items, trayItem{"", status}, trayItem{"-", ""})
	if s != nil {
		m.Items = append(m.Items, trayItem{"copy", tr(L, "Copy link")}, trayItem{"stop", tr(L, "Stop sharing")})
	}
	m.Items = append(m.Items, trayItem{"open", tr(L, "Open Ferry")}, trayItem{"-", ""}, trayItem{"quit", tr(L, "Quit Ferry")})
	return m
}

// startTray shows the icon and keeps its menu up to date. It returns false
// where there is no tray (Linux), so Ferry behaves as before.
func (a *app) startTray() bool {
	shareFolderHook = func(path string) {
		a.offerShare(path)
		a.showWindow()
	}
	if !trayStart(a.trayClick) {
		return false
	}
	go func() {
		var last string
		for {
			m := a.trayMenu()
			key := m.Tip
			for _, it := range m.Items {
				key += "\x00" + it.ID + it.Label
			}
			if key != last {
				trayUpdate(m)
				last = key
			}
			select {
			case <-a.quit:
				return
			case <-time.After(2 * time.Second):
			}
		}
	}()
	return true
}

func (a *app) trayClick(id string) {
	switch id {
	case "open":
		a.showWindow()
	case "copy":
		a.mu.Lock()
		s := a.cur
		a.mu.Unlock()
		if s == nil {
			return
		}
		var link string
		if us := s.lanURLs(); len(us) > 0 {
			link = us[0]
		}
		if s.cfg.internet {
			if u, _ := s.tunnel(); u != "" {
				link = u // the one that works for everyone
			}
		}
		if link != "" && copyToClipboard(link) {
			a.notes.now(tr(a.lang(), "Link copied"), link)
		}
	case "stop":
		a.stop(nil)
	case "quit":
		a.stopApp()
	}
}
