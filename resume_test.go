package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	ftpserver "github.com/fclairamb/ftpserverlib"
)

// dialTest connects to a test server, trusting its key on the way.
func dialTest(t *testing.T, c remoteConfig) remoteFS {
	t.Helper()
	trust := &trustStore{path: filepath.Join(t.TempDir(), "trusted.json")}
	fs, err := dialRemote(c, trust)
	var te *trustError
	if errors.As(err, &te) {
		c.Trust = te.Fingerprint
		fs, err = dialRemote(c, trust)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { fs.Close() })
	return fs
}

// TestResume stops halfway on purpose, then checks that Resume sends only
// the rest and the file comes out whole, both ways, over SFTP and FTP.
func TestResume(t *testing.T) {
	servers := map[string]func(t *testing.T, root string) remoteConfig{
		"sftp": func(t *testing.T, root string) remoteConfig {
			if runtime.GOOS == "windows" {
				t.Skip("the test SFTP server does not serve Windows paths")
			}
			addr, _ := startSFTP(t, root)
			host, port, _ := net.SplitHostPort(addr)
			return remoteConfig{Protocol: "sftp", Host: host, Port: atoi(port), User: "me", Password: "pw"}
		},
		"ftp": func(t *testing.T, root string) remoteConfig {
			host, port := startFTP(t, root, ftpserver.ClearOrEncrypted)
			return remoteConfig{Protocol: "ftp", Host: host, Port: port, User: "me", Password: "pw"}
		},
	}
	data := bytes.Repeat([]byte("0123456789abcdef"), 40000) // 640 KB
	for name, start := range servers {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			c := start(t, root)
			fs := &resumeSpy{remoteFS: dialTest(t, c)}
			home, err := fs.Home()
			if err != nil {
				t.Fatal(err)
			}
			remote := home + "/big.bin"
			if home == "/" {
				remote = "/big.bin"
			}

			// Download: the first 200 KB arrived before the connection dropped.
			os.WriteFile(filepath.Join(root, "big.bin"), data, 0o644)
			local := filepath.Join(t.TempDir(), "big.bin")
			os.WriteFile(partPath(local), data[:200000], 0o644)
			d := &transfer{name: "big.bin", local: local, remote: remote, size: int64(len(data)), resume: true}
			if _, err := download(context.Background(), fs, d); err != nil {
				t.Fatal(err)
			}
			if got, _ := os.ReadFile(local); !bytes.Equal(got, data) {
				t.Fatalf("resumed download is wrong: %d bytes", len(got))
			}
			if _, err := os.Stat(partPath(local)); err == nil {
				t.Fatal("the part file was left behind")
			}
			if fs.from != 200000 {
				t.Fatalf("download did not carry on from the part (asked from %d)", fs.from)
			}

			// A part that does not fit the server's file any more starts over.
			os.Remove(local)
			os.WriteFile(partPath(local), data[:200000], 0o644)
			d = &transfer{name: "big.bin", local: local, remote: remote, size: 123, resume: true}
			download(context.Background(), fs, d)
			if got, _ := os.ReadFile(local); !bytes.Equal(got, data) {
				t.Fatalf("download that should have started over is wrong: %d bytes", len(got))
			}

			// Upload: the server already has the first 300 KB.
			src := filepath.Join(t.TempDir(), "up.bin")
			os.WriteFile(src, data, 0o644)
			fi, _ := os.Stat(src)
			os.WriteFile(filepath.Join(root, "up.bin"), data[:300000], 0o644)
			u := &transfer{up: true, name: "up.bin", local: src, remote: filepath.ToSlash(filepath.Join(filepath.Dir(remote), "up.bin")),
				size: int64(len(data)), localMod: fi.ModTime(), resume: true}
			if _, err := upload(context.Background(), fs, u); err != nil {
				t.Fatal(err)
			}
			if got, _ := os.ReadFile(filepath.Join(root, "up.bin")); !bytes.Equal(got, data) {
				t.Fatalf("resumed upload is wrong: %d bytes", len(got))
			}
			if fs.from != 300000 {
				t.Fatalf("upload did not carry on from the server's piece (sent from %d)", fs.from)
			}

			// If the file here changed since it was queued, it is sent again in full.
			os.WriteFile(filepath.Join(root, "up.bin"), []byte("old piece"), 0o644)
			u = &transfer{up: true, name: "up.bin", local: src, remote: u.remote, localMod: fi.ModTime().Add(-time.Hour), resume: true}
			if _, err := upload(context.Background(), fs, u); err != nil {
				t.Fatal(err)
			}
			if got, _ := os.ReadFile(filepath.Join(root, "up.bin")); !bytes.Equal(got, data) {
				t.Fatalf("changed file was not sent again in full: %d bytes", len(got))
			}
		})
	}
}

// TestUnfinishedTransfersComeBack checks that stopped transfers are kept in
// transfers.json and offered again, as stopped, the next time Ferry opens.
func TestUnfinishedTransfersComeBack(t *testing.T) {
	stop := make(chan struct{})
	defer close(stop)
	fs := &fakeFS{slow: stop}
	a, h := remoteTestApp(t)
	a.dialRemote = func(remoteConfig, *trustStore) (remoteFS, error) { return fs, nil }
	call(t, h, "/api/remote/connect", map[string]any{"protocol": "ftp", "host": "fake", "user": "pi"})
	dest := t.TempDir()
	call(t, h, "/api/transfer", map[string]any{"up": false, "localDir": dest, "remoteDir": "/",
		"items": []map[string]any{{"name": "big.iso", "size": 1 << 30}}})
	time.Sleep(50 * time.Millisecond)
	call(t, h, "/api/transfer/cancel", map[string]any{"id": 0})
	waitTransfers(t, a)

	// A new Ferry with the same settings folder.
	b := &app{token: "secret", port: 47615, dir: a.dir, quit: make(chan struct{})}
	h2 := b.routes()
	vs := b.remote().queue.views()
	if len(vs) != 1 || vs[0].Name != "big.iso" || vs[0].State != "failed" || !vs[0].Resumable {
		t.Fatalf("after reopening: %+v", vs)
	}
	// Resume before connecting says what to do.
	if code, out := panelCall(t, h2, "POST", "/api/transfer/resume", `{"id":`+strconv.Itoa(vs[0].ID)+`}`); code != 400 || !strings.Contains(out["error"].(string), "connect") {
		t.Fatalf("resume while not connected: %d %v", code, out)
	}
	// Clearing forgets it for good.
	call(t, h2, "/api/transfer/clear", map[string]any{})
	if _, err := os.Stat(filepath.Join(a.dir, "transfers.json")); err == nil {
		t.Fatal("transfers.json should be gone once nothing is left to resume")
	}
}

// TestParallelFallsBackWhenRefused: a server that allows only one
// connection makes Ferry carry on one at a time instead of failing.
func TestParallelFallsBackWhenRefused(t *testing.T) {
	a, h := remoteTestApp(t)
	fs := &fakeFS{files: map[string]string{"/a.txt": "a", "/b.txt": "b", "/c.txt": "c"}}
	var conns int
	var mu = make(chan struct{}, 1)
	mu <- struct{}{}
	a.dialRemote = func(remoteConfig, *trustStore) (remoteFS, error) {
		<-mu
		defer func() { mu <- struct{}{} }()
		conns++
		if conns > 2 { // browsing + one transfer
			return nil, errors.New("421 too many connections")
		}
		return &slowFS{fakeFS: fs}, nil
	}
	call(t, h, "/api/remote/connect", map[string]any{"protocol": "ftp", "host": "fake"})
	dest := t.TempDir()
	call(t, h, "/api/transfer", map[string]any{"up": false, "localDir": dest, "remoteDir": "/",
		"items": []map[string]any{{"name": "a.txt", "size": 1}, {"name": "b.txt", "size": 1}, {"name": "c.txt", "size": 1}}})
	for _, v := range waitTransfers(t, a) {
		if v.State != "done" {
			t.Fatalf("%s: %s %s", v.Name, v.State, v.Error)
		}
	}
	for _, n := range []string{"a.txt", "b.txt", "c.txt"} {
		if _, err := os.Stat(filepath.Join(dest, n)); err != nil {
			t.Fatal(err)
		}
	}
}

// slowFS holds each download open briefly so a second worker overlaps.
type slowFS struct{ *fakeFS }

func (s *slowFS) Open(p string) (io.ReadCloser, error) {
	time.Sleep(50 * time.Millisecond)
	return s.fakeFS.Open(p)
}

// resumeSpy notes the offset of the last resume that the server accepted.
type resumeSpy struct {
	remoteFS
	from int64
}

func (s *resumeSpy) OpenFrom(p string, off int64) (io.ReadCloser, error) {
	rc, err := s.remoteFS.OpenFrom(p, off)
	if err == nil {
		s.from = off
	}
	return rc, err
}

func (s *resumeSpy) CreateFrom(p string, r io.Reader, off int64) error {
	err := s.remoteFS.CreateFrom(p, r, off)
	if err == nil {
		s.from = off
	}
	return err
}
