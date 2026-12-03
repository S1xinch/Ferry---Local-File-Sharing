package main

import (
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Kinds of desktop notification, each with its own switch in Settings.
const (
	noteUploads   = "uploads"   // a visitor sent files
	noteTexts     = "texts"     // a visitor sent a text
	noteTransfers = "transfers" // a long Transfer files batch finished
	noteUpdate    = "update"    // a new version is downloaded
)

// noteGroupWait is how long Ferry waits for more of the same before showing
// a notification, so ten photos make one notification and not ten.
var noteGroupWait = 4 * time.Second

// notifier turns events into desktop notifications: grouped by kind and
// sender, quiet when that kind is switched off, and quiet while the person
// is looking at the Ferry window anyway.
type notifier struct {
	mu      sync.Mutex
	pending map[string]*noteGroup
	focus   time.Time // when the window last said it has focus

	show  func(title, body string) // shows one notification; set per system
	lang  func() string            // the language to write it in; nil for English
	quiet func(kind string) bool   // true when Settings switched the kind off
}

type noteGroup struct {
	kind, from string
	n          int
	first      string
}

// note records one event. from is who it came from (a device name), n how
// many things it counts (files sent in one go), detail the text itself.
func (nt *notifier) note(kind, from string, n int, detail string) {
	if nt == nil || nt.show == nil || (nt.quiet != nil && nt.quiet(kind)) {
		return
	}
	nt.mu.Lock()
	defer nt.mu.Unlock()
	if time.Since(nt.focus) < 4*time.Second {
		return // the window is in front, its own lists already show this
	}
	if nt.pending == nil {
		nt.pending = map[string]*noteGroup{}
	}
	key := kind + "\x00" + from
	if g := nt.pending[key]; g != nil {
		g.n += n
		return
	}
	nt.pending[key] = &noteGroup{kind: kind, from: from, n: n, first: detail}
	time.AfterFunc(noteGroupWait, func() {
		nt.mu.Lock()
		g := nt.pending[key]
		delete(nt.pending, key)
		nt.mu.Unlock()
		if g != nil {
			L := "en"
			if nt.lang != nil {
				L = nt.lang()
			}
			title, body := g.text(L)
			nt.show(title, body)
		}
	})
}

// now shows a notification straight away, for something the person just
// did from the tray.
func (nt *notifier) now(title, body string) {
	if nt != nil && nt.show != nil {
		nt.show(title, body)
	}
}

// focused is called while the window is in front.
func (nt *notifier) focused() {
	if nt == nil {
		return
	}
	nt.mu.Lock()
	nt.focus = time.Now()
	nt.mu.Unlock()
}

// trn picks the singular or plural English text and translates it.
func trn(lang string, n int, one, many string, args ...any) string {
	if n == 1 {
		return tr(lang, one, args...)
	}
	return tr(lang, many, append([]any{"n", n}, args...)...)
}

func (g *noteGroup) text(L string) (title, body string) {
	switch g.kind {
	case noteUploads:
		return tr(L, "Files arrived"), trn(L, g.n, "{name} sent you 1 file.", "{name} sent you {n} files.", "name", g.from)
	case noteTexts:
		if g.n > 1 {
			return tr(L, "New texts"), tr(L, "{name} sent you {n} texts.", "name", g.from, "n", g.n)
		}
		return tr(L, "Text from {name}", "name", g.from), shorten(g.first, 120)
	case noteTransfers:
		return tr(L, "Transfers finished"), g.first
	case noteUpdate:
		return tr(L, "Ferry update ready"), g.first
	}
	return "Ferry", g.first
}

// shorten keeps a notification to one or two lines.
func shorten(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:max-3])) + "..."
}

// transfersNote is the notification for a finished batch of transfers.
func transfersNote(L string, done, failed int) string {
	switch {
	case failed == 0:
		return trn(L, done, "1 file finished.", "{n} files finished.")
	case done == 0:
		return trn(L, failed, "1 transfer did not finish. Open Ferry to see why.", "{n} transfers did not finish. Open Ferry to see why.")
	}
	return trn(L, done, "1 file finished, {failed} did not. Open Ferry to see why.", "{n} files finished, {failed} did not. Open Ferry to see why.", "failed", failed)
}

// longBatch is how long a batch of transfers must take before Ferry tells
// you it finished; quick ones you are still watching.
const longBatch = 20 * time.Second
