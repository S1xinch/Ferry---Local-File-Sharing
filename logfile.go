package main

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The problem log: everything logf notes also goes to ferry.log in the
// settings folder, so "Copy details" in Settings can hand it to a bug report.
// It rolls over at logLimit and keeps one older file.
const (
	logName  = "ferry.log"
	logLimit = 1 << 20
)

var logFile struct {
	mu   sync.Mutex
	path string
	f    *os.File
	size int64
}

// startProblemLog starts writing the problem log in dir. Failing is fine: Ferry works
// the same without it.
func startProblemLog(dir string) {
	logFile.mu.Lock()
	defer logFile.mu.Unlock()
	logFile.path = filepath.Join(dir, logName)
	f, err := os.OpenFile(logFile.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	logFile.f = f
	if info, err := f.Stat(); err == nil {
		logFile.size = info.Size()
	}
}

func stopProblemLog() {
	logFile.mu.Lock()
	defer logFile.mu.Unlock()
	if logFile.f != nil {
		logFile.f.Close()
		logFile.f = nil
	}
}

func writeLog(line string) {
	logFile.mu.Lock()
	defer logFile.mu.Unlock()
	if logFile.f == nil {
		return
	}
	line = time.Now().Format("2006-01-02 ") + scrub(line) + "\n"
	if logFile.size+int64(len(line)) > logLimit {
		logFile.f.Close()
		os.Rename(logFile.path, logFile.path+".1")
		f, err := os.OpenFile(logFile.path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			logFile.f = nil
			return
		}
		logFile.f, logFile.size = f, 0
	}
	n, _ := io.WriteString(logFile.f, line)
	logFile.size += int64(n)
}

var secretParam = regexp.MustCompile(`([?&](?:k|t|token|pin)=)[^&\s]+`)

// scrub keeps private things out of the log: login tokens in links, and the
// person's own name in folder paths (their home folder becomes "~").
func scrub(s string) string {
	s = secretParam.ReplaceAllString(s, "${1}[hidden]")
	if home, err := os.UserHomeDir(); err == nil && len(home) > 1 {
		s = strings.ReplaceAll(s, home, "~")
	}
	return s
}

// tailLog returns up to n of the newest lines in the problem log.
func tailLog(n int) []string {
	logFile.mu.Lock()
	path := logFile.path
	logFile.mu.Unlock()
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	// The newest lines are at the end; 64 KB holds a few hundred of them.
	if info, err := f.Stat(); err == nil && info.Size() > 64<<10 {
		f.Seek(-64<<10, io.SeekEnd)
	}
	data, _ := io.ReadAll(f)
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(data) >= 64<<10 && len(lines) > 1 {
		lines = lines[1:] // the first one is probably cut off
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	if len(lines) == 1 && lines[0] == "" {
		return nil
	}
	return lines
}

// details is what "Copy details" puts on the clipboard for a bug report.
func (a *app) details(r *http.Request) (any, error) {
	var b bytes.Buffer
	b.WriteString("Ferry " + version + " on " + runtime.GOOS + " " + runtime.GOARCH + "\n")
	a.mu.Lock()
	switch {
	case a.cur != nil:
		b.WriteString("Sharing: " + a.settings.Mode + "\n")
	case a.mir != nil:
		b.WriteString("Receiving from another computer\n")
	}
	a.mu.Unlock()
	lines := tailLog(200)
	if len(lines) == 0 {
		b.WriteString("\n(no log yet)\n")
	} else {
		b.WriteString("\nLast " + strconv.Itoa(len(lines)) + " log lines:\n" + strings.Join(lines, "\n") + "\n")
	}
	return map[string]string{"text": b.String()}, nil
}
