package main

import (
	"strings"
	"sync"
	"testing"
	"time"
)

type shownNotes struct {
	mu   sync.Mutex
	list []string
}

func (s *shownNotes) show(title, body string) {
	s.mu.Lock()
	s.list = append(s.list, title+": "+body)
	s.mu.Unlock()
}

func (s *shownNotes) get() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string{}, s.list...)
}

func TestNotificationsAreGrouped(t *testing.T) {
	old := noteGroupWait
	noteGroupWait = 50 * time.Millisecond
	defer func() { noteGroupWait = old }()

	var got shownNotes
	quiet := map[string]bool{noteUpdate: true}
	nt := &notifier{show: got.show, quiet: func(k string) bool { return quiet[k] }}
	nt.note(noteUploads, "iPhone", 2, "")
	nt.note(noteUploads, "iPhone", 3, "")
	nt.note(noteTexts, "Pixel", 1, "  see you\\nat   five  ")
	nt.note(noteUpdate, "", 1, "switched off")
	time.Sleep(200 * time.Millisecond)
	list := strings.Join(got.get(), "\n")
	if !strings.Contains(list, "Files arrived: iPhone sent you 5 files.") ||
		!strings.Contains(list, "Text from Pixel: see you\\nat five") || strings.Contains(list, "switched off") ||
		len(got.get()) != 2 {
		t.Fatalf("notifications:\n%s", list)
	}

	// Nothing while the window is in front.
	nt.focused()
	nt.note(noteTexts, "Pixel", 1, "hello")
	time.Sleep(120 * time.Millisecond)
	if len(got.get()) != 2 {
		t.Fatalf("notified while the window was in front: %v", got.get())
	}

	var none *notifier // tests and the terminal version have none
	none.note(noteTexts, "x", 1, "y")
	none.focused()
}

func TestNotificationTexts(t *testing.T) {
	cases := map[string]string{
		transfersNote("en", 1, 0):               "1 file finished.",
		transfersNote("en", 4, 1):               "4 files finished, 1 did not. Open Ferry to see why.",
		transfersNote("en", 0, 2):               "2 transfers did not finish. Open Ferry to see why.",
		shorten(strings.Repeat("ab ", 100), 20): "ab ab ab ab ab ab...",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	g := &noteGroup{kind: noteTexts, from: "iPad", n: 3}
	if title, body := g.text("en"); title != "New texts" || body != "iPad sent you 3 texts." {
		t.Errorf("grouped texts: %q %q", title, body)
	}
}
