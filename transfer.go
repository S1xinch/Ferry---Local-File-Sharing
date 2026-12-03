package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// A transfer moves one file or folder between this computer and the server.
// Folders are expanded into their contents when their turn comes.
type transfer struct {
	id     int
	up     bool // true: this computer to the server
	name   string
	local  string
	remote string
	dir    bool
	size   int64
	done   atomic.Int64
	state  string // queued, running, done, failed, cancelled
	err    string
	mod    time.Time // the server's modified time, kept on downloads

	server      string    // key of the server it goes to
	serverLabel string    // for messages, like sftp://pi@nas
	localMod    time.Time // uploads: the file's time when queued, so a resume never mixes two versions
	resume      bool      // carry on from a partial file instead of starting over
	cancel      context.CancelFunc
}

// transferView is what the app window shows for each transfer.
type transferView struct {
	ID        int    `json:"id"`
	Up        bool   `json:"up"`
	Name      string `json:"name"`
	Dir       bool   `json:"dir"`
	Size      int64  `json:"size"`
	Done      int64  `json:"done"`
	State     string `json:"state"`
	Error     string `json:"error,omitempty"`
	Resumable bool   `json:"resumable,omitempty"` // failed or cancelled: Resume can pick it up
}

// transferQueue runs transfers on connections of its own, so browsing the
// server stays quick while big files move. Up to parallel() run at once,
// each worker with its own connection.
type transferQueue struct {
	mu       sync.Mutex
	jobs     []*transfer
	nextID   int
	workers  int
	limit    int           // lowered when the server refuses another connection; 0 for no limit
	cfg      *remoteConfig // the server transfers go to; nil when disconnected
	trust    *trustStore
	dial     func(remoteConfig, *trustStore) (remoteFS, error)
	onDone   func(t *transfer) // called after each finished item, for the Activity list
	parallel func() int        // how many at once, from Settings; nil means defaultParallel
	file     string            // where unfinished transfers are kept between runs; "" for nowhere

	// A batch is everything from the queue starting until it is empty again.
	batchStart        time.Time
	batchOK, batchBad int
	onIdle            func(ok, failed int, took time.Duration) // when a batch ends
}

const (
	maxFinishedShown = 200
	defaultParallel  = 2
	maxParallel      = 3
)

func (q *transferQueue) allowedLocked() int {
	n := defaultParallel
	if q.parallel != nil {
		n = q.parallel()
	}
	n = max(1, min(n, maxParallel))
	if q.limit > 0 {
		n = min(n, q.limit)
	}
	return n
}

func (q *transferQueue) views() []transferView {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make([]transferView, 0, len(q.jobs))
	for _, t := range q.jobs {
		out = append(out, transferView{ID: t.id, Up: t.up, Name: t.name, Dir: t.dir,
			Size: t.size, Done: t.done.Load(), State: t.state, Error: t.err,
			Resumable: t.state == "failed" || t.state == "cancelled"})
	}
	return out
}

// setServer points the queue at a server, or at nothing. Anything waiting
// for a different server is cancelled.
func (q *transferQueue) setServer(c *remoteConfig) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if c != nil && q.cfg != nil && c.key() == q.cfg.key() {
		q.cfg = c // the same server again: keep going
		return
	}
	for _, t := range q.jobs {
		switch t.state {
		case "queued":
			t.state = "cancelled"
		case "running":
			if t.cancel != nil {
				t.cancel()
			}
		}
	}
	q.cfg, q.limit = c, 0
	q.saveLocked()
}

func (q *transferQueue) add(ts []*transfer) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, t := range ts {
		q.nextID++
		t.id, t.state = q.nextID, "queued"
		if q.cfg != nil {
			t.server, t.serverLabel = q.cfg.key(), q.cfg.label()
		}
		if t.up && !t.dir {
			if fi, err := os.Stat(t.local); err == nil {
				t.localMod = fi.ModTime()
			}
		}
		q.jobs = append(q.jobs, t)
	}
	q.trim()
	q.saveLocked()
	q.startLocked()
}

// startLocked starts workers until there is one for each waiting transfer,
// up to the number allowed at once.
func (q *transferQueue) startLocked() {
	if q.cfg == nil {
		return
	}
	queued := 0
	for _, t := range q.jobs {
		if t.state == "queued" {
			queued++
		}
	}
	if queued > 0 && (q.batchStart.IsZero() || q.workers == 0) {
		q.batchStart, q.batchOK, q.batchBad = time.Now(), 0, 0
	}
	for q.workers < q.allowedLocked() && q.workers < queued {
		q.workers++
		go q.work()
	}
}

// trim drops the oldest finished transfers so the list stays readable.
func (q *transferQueue) trim() {
	finished := 0
	for _, t := range q.jobs {
		if t.state != "queued" && t.state != "running" {
			finished++
		}
	}
	if finished <= maxFinishedShown {
		return
	}
	keep := q.jobs[:0]
	for _, t := range q.jobs {
		if finished > maxFinishedShown && t.state != "queued" && t.state != "running" {
			finished--
			continue
		}
		keep = append(keep, t)
	}
	q.jobs = keep
}

// cancelJob stops one transfer, or all of them when id is 0.
func (q *transferQueue) cancelJob(id int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, t := range q.jobs {
		if id != 0 && t.id != id {
			continue
		}
		switch t.state {
		case "queued":
			t.state = "cancelled"
		case "running":
			if t.cancel != nil {
				t.cancel()
			}
		}
	}
	q.saveLocked()
}

// resumeJob puts a failed or cancelled transfer back in the queue, carrying
// on from where it stopped. id 0 resumes every one for the connected server.
func (q *transferQueue) resumeJob(id int) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.cfg == nil {
		return errors.New("connect to the server first")
	}
	key, n := q.cfg.key(), 0
	for _, t := range q.jobs {
		if (id != 0 && t.id != id) || (t.state != "failed" && t.state != "cancelled") {
			continue
		}
		if t.server != "" && t.server != key {
			if id != 0 {
				return errors.New("this transfer was for " + t.serverLabel + ". Connect to it first, then click Resume")
			}
			continue
		}
		t.state, t.err, t.resume, t.server, t.serverLabel = "queued", "", true, key, q.cfg.label()
		t.done.Store(0)
		n++
	}
	if n == 0 && id != 0 {
		return errors.New("that transfer cannot be resumed")
	}
	q.saveLocked()
	q.startLocked()
	return nil
}

// clearFinished removes everything that is no longer waiting or running,
// along with the partial downloads of ones that will not be resumed now.
func (q *transferQueue) clearFinished() {
	q.mu.Lock()
	defer q.mu.Unlock()
	keep := q.jobs[:0]
	for _, t := range q.jobs {
		switch t.state {
		case "queued", "running":
			keep = append(keep, t)
		case "failed", "cancelled":
			if !t.up && !t.dir {
				os.Remove(partPath(t.local))
			}
		}
	}
	q.jobs = keep
	q.saveLocked()
}

func (q *transferQueue) busy() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.activeLocked()
}

func (q *transferQueue) activeLocked() bool {
	for _, t := range q.jobs {
		if t.state == "queued" || t.state == "running" {
			return true
		}
	}
	return false
}

func (q *transferQueue) runningLocked() int {
	n := 0
	for _, t := range q.jobs {
		if t.state == "running" {
			n++
		}
	}
	return n
}

// work is one worker: it takes the next waiting transfer, runs it on its own
// connection, and stops when nothing is left.
func (q *transferQueue) work() {
	var fs remoteFS
	fsKey := ""
	defer func() {
		if fs != nil {
			fs.Close()
		}
	}()
	for {
		q.mu.Lock()
		var t *transfer
		for _, j := range q.jobs {
			if j.state == "queued" {
				t = j
				break
			}
		}
		if t == nil || q.cfg == nil || q.workers > q.allowedLocked() {
			q.workers--
			q.mu.Unlock()
			return
		}
		t.state = "running"
		ctx, cancel := context.WithCancel(context.Background())
		t.cancel = cancel
		cfg := *q.cfg
		q.mu.Unlock()

		if fs != nil && fsKey != cfg.key() {
			go fs.Close()
			fs = nil
		}
		var children []*transfer
		var err error
		if fs == nil {
			fs, err = q.dial(cfg, q.trust)
			fsKey = cfg.key()
			if err != nil {
				fs = nil
				q.mu.Lock()
				if others := q.runningLocked() - 1; others > 0 && ctx.Err() == nil {
					// Many FTP servers allow only one or two connections per
					// person. Carry on with the ones that are open.
					t.state, t.cancel = "queued", nil
					q.limit = others
					q.workers--
					q.mu.Unlock()
					cancel()
					logf("The server refused another connection, so Ferry will do %d transfer(s) at a time", others)
					return
				}
				q.mu.Unlock()
			}
		}
		if err == nil {
			children, err = runTransfer(ctx, fs, t)
		}
		stopped := ctx.Err() != nil
		cancel()

		q.mu.Lock()
		t.cancel = nil
		switch {
		case stopped && (err != nil || t.dir):
			t.state, t.err = "cancelled", ""
		case err != nil:
			t.state, t.err = "failed", friendlyTransferError(err)
		default:
			t.state, t.resume = "done", false
		}
		// After any failure the connection may be stuck halfway through a
		// file, so the next transfer starts on a fresh one.
		if (err != nil || stopped) && fs != nil {
			go fs.Close()
			fs = nil
		}
		if len(children) > 0 && t.state == "done" {
			// Put the folder's contents right after it, in order.
			for _, c := range children {
				q.nextID++
				c.id, c.state, c.server, c.serverLabel = q.nextID, "queued", t.server, t.serverLabel
			}
			pos := len(q.jobs) // the folder was cleared from the list meanwhile
			for i, j := range q.jobs {
				if j == t {
					pos = i + 1
				}
			}
			rest := append(children, q.jobs[pos:]...)
			q.jobs = append(q.jobs[:pos], rest...)
			q.startLocked()
		}
		if !t.dir && t.state == "done" {
			q.batchOK++
		} else if t.state == "failed" {
			q.batchBad++
		}
		q.trim()
		q.saveLocked()
		cb := q.onDone
		var idle func()
		if !q.batchStart.IsZero() && !q.activeLocked() {
			ok, bad, took, f := q.batchOK, q.batchBad, time.Since(q.batchStart), q.onIdle
			q.batchStart = time.Time{}
			if f != nil {
				idle = func() { f(ok, bad, took) }
			}
		}
		q.mu.Unlock()
		if cb != nil && !t.dir {
			cb(t)
		}
		if idle != nil {
			idle()
		}
	}
}

// savedTransfer is an unfinished transfer kept in transfers.json, so it can
// be resumed after Ferry restarts.
type savedTransfer struct {
	Up          bool      `json:"up"`
	Name        string    `json:"name"`
	Local       string    `json:"local"`
	Remote      string    `json:"remote"`
	Dir         bool      `json:"dir,omitempty"`
	Size        int64     `json:"size,omitempty"`
	Mod         time.Time `json:"mod,omitempty"`
	LocalMod    time.Time `json:"localMod,omitempty"`
	Server      string    `json:"server"`
	ServerLabel string    `json:"serverLabel"`
}

func (q *transferQueue) saveLocked() {
	if q.file == "" {
		return
	}
	var out []savedTransfer
	for _, t := range q.jobs {
		if t.state == "done" || t.server == "" {
			continue
		}
		out = append(out, savedTransfer{Up: t.up, Name: t.name, Local: t.local, Remote: t.remote, Dir: t.dir,
			Size: t.size, Mod: t.mod, LocalMod: t.localMod, Server: t.server, ServerLabel: t.serverLabel})
	}
	if len(out) == 0 {
		os.Remove(q.file)
		return
	}
	writeJSON(q.file, out)
}

// load brings back transfers that were unfinished when Ferry last closed.
// They wait as stopped until the person connects and clicks Resume.
func (q *transferQueue) load() {
	if q.file == "" {
		return
	}
	b, err := os.ReadFile(q.file)
	if err != nil {
		return
	}
	var saved []savedTransfer
	if json.Unmarshal(b, &saved) != nil {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, s := range saved {
		if !filepath.IsAbs(s.Local) || s.Remote == "" {
			continue
		}
		q.nextID++
		q.jobs = append(q.jobs, &transfer{id: q.nextID, up: s.Up, name: s.Name, local: s.Local, remote: s.Remote,
			dir: s.Dir, size: s.Size, mod: s.Mod, localMod: s.LocalMod, server: s.Server, serverLabel: s.ServerLabel,
			state: "failed", err: "Ferry closed before this finished. Connect to " + s.ServerLabel + " and click Resume"})
	}
}

// runTransfer does one item. For a folder it creates the folder on the other
// side and returns its contents as new transfers.
func runTransfer(ctx context.Context, fs remoteFS, t *transfer) ([]*transfer, error) {
	if t.up {
		return upload(ctx, fs, t)
	}
	return download(ctx, fs, t)
}

func upload(ctx context.Context, fs remoteFS, t *transfer) ([]*transfer, error) {
	if t.dir {
		if err := fs.Mkdir(t.remote); err != nil {
			// Fine if it is already there.
			if _, lerr := fs.List(t.remote); lerr != nil {
				return nil, err
			}
		}
		entries, err := os.ReadDir(t.local)
		if err != nil {
			return nil, err
		}
		var out []*transfer
		for _, e := range entries {
			if e.Type()&os.ModeSymlink != 0 || (!e.IsDir() && !e.Type().IsRegular()) {
				continue // links could loop forever, and devices are not files
			}
			c := &transfer{up: true, name: path.Join(t.name, e.Name()), dir: e.IsDir(),
				local: filepath.Join(t.local, e.Name()), remote: path.Join(t.remote, e.Name())}
			if !c.dir {
				if fi, err := e.Info(); err == nil {
					c.size = fi.Size()
				}
			}
			out = append(out, c)
		}
		return out, nil
	}
	f, err := os.Open(t.local)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var off int64
	if t.resume {
		off = uploadOffset(fs, f, t)
	}
	if off > 0 {
		if _, err := f.Seek(off, io.SeekStart); err != nil {
			return nil, err
		}
		t.done.Store(off)
		err = fs.CreateFrom(t.remote, &progressReader{ctx: ctx, r: f, n: &t.done}, off)
		if err == nil || t.done.Load() != off || ctx.Err() != nil {
			return nil, err
		}
		// Nothing was sent: the server will not resume, so start over.
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return nil, err
		}
		t.done.Store(0)
	}
	return nil, fs.Create(t.remote, &progressReader{ctx: ctx, r: f, n: &t.done})
}

// uploadOffset is how much of the file the server already has from an
// earlier try, or 0 to start over: when the file here changed since it was
// queued, or the server's copy is not a shorter piece of it.
func uploadOffset(fs remoteFS, f *os.File, t *transfer) int64 {
	fi, err := f.Stat()
	if err != nil || (!t.localMod.IsZero() && !fi.ModTime().Equal(t.localMod)) {
		return 0
	}
	have, err := fs.Size(t.remote)
	if err != nil || have <= 0 || have >= fi.Size() {
		return 0
	}
	return have
}

// partPath is where a download is written until it is complete.
func partPath(local string) string {
	return filepath.Join(filepath.Dir(local), "."+filepath.Base(local)+".ferry-part")
}

func download(ctx context.Context, fs remoteFS, t *transfer) ([]*transfer, error) {
	if t.dir {
		if err := os.MkdirAll(t.local, 0o755); err != nil {
			return nil, err
		}
		entries, err := fs.List(t.remote)
		if err != nil {
			return nil, err
		}
		var out []*transfer
		for _, e := range entries {
			if !safeName(e.Name) {
				continue
			}
			out = append(out, &transfer{name: path.Join(t.name, e.Name), dir: e.Dir, size: e.Size, mod: e.Mod,
				local: filepath.Join(t.local, e.Name), remote: path.Join(t.remote, e.Name)})
		}
		return out, nil
	}
	// Write to a hidden file first, so a stopped download never leaves a
	// half-finished file that looks complete. It is kept after a failure or
	// a cancel so Resume can carry on from it.
	part := partPath(t.local)
	var off int64
	if t.resume {
		off = downloadOffset(fs, part, t)
	}
	var rc io.ReadCloser
	var err error
	if off > 0 {
		if rc, err = fs.OpenFrom(t.remote, off); err != nil {
			off = 0 // the server will not resume: start over
		}
	}
	if off == 0 {
		if rc, err = fs.Open(t.remote); err != nil {
			return nil, err
		}
	}
	flags := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	if off > 0 {
		flags = os.O_WRONLY | os.O_APPEND
	}
	out, err := os.OpenFile(part, flags, 0o644)
	if err != nil {
		rc.Close()
		return nil, err
	}
	t.done.Store(off)
	_, err = io.Copy(out, &progressReader{ctx: ctx, r: rc, n: &t.done})
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if rerr := rc.Close(); err == nil {
		err = rerr
	}
	if err != nil {
		return nil, err
	}
	if off > 0 && t.size > 0 {
		// A resumed file must come out the right size, or the two pieces did not match.
		if fi, serr := os.Stat(part); serr == nil && fi.Size() != t.size {
			os.Remove(part)
			return nil, fmt.Errorf("the file arrived with %d bytes instead of %d", fi.Size(), t.size)
		}
	}
	if err := os.Rename(part, t.local); err != nil {
		os.Remove(part)
		return nil, err
	}
	if !t.mod.IsZero() {
		os.Chtimes(t.local, t.mod, t.mod)
	}
	return nil, nil
}

// downloadOffset is how much of the file arrived on an earlier try, or 0 to
// start over: when the server's file changed size since it was listed.
func downloadOffset(fs remoteFS, part string, t *transfer) int64 {
	fi, err := os.Stat(part)
	if err != nil || fi.Size() <= 0 {
		return 0
	}
	now, err := fs.Size(t.remote)
	if err != nil || (t.size > 0 && now != t.size) || fi.Size() >= now {
		return 0
	}
	return fi.Size()
}

// progressReader counts bytes as they pass and stops when cancelled.
type progressReader struct {
	ctx context.Context
	r   io.Reader
	n   *atomic.Int64
}

func (p *progressReader) Read(b []byte) (int, error) {
	if err := p.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := p.r.Read(b)
	p.n.Add(int64(n))
	return n, err
}

func friendlyTransferError(err error) string {
	msg := err.Error()
	switch {
	case errors.Is(err, os.ErrPermission), strings.Contains(msg, "550"), strings.Contains(msg, "permission denied"):
		return "not allowed: " + msg
	case errors.Is(err, os.ErrNotExist):
		return "not found: " + msg
	case isConnLost(err):
		return "the connection dropped: " + msg
	}
	return msg
}
