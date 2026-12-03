package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"errors"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	ftpserver "github.com/fclairamb/ftpserverlib"
	"github.com/spf13/afero"
)

// testFTP is a real FTP server for the tests, in one of three modes: plain,
// TLS after connecting (explicit, "FTP over TLS") or TLS from the start
// (implicit, "FTPS"). It serves root with user "me" and password "pw".
type testFTP struct {
	root string
	addr string
	tls  ftpserver.TLSRequirement
	cert tls.Certificate
}

func (d *testFTP) GetSettings() (*ftpserver.Settings, error) {
	return &ftpserver.Settings{ListenAddr: d.addr, TLSRequired: d.tls, PublicHost: "127.0.0.1"}, nil
}
func (d *testFTP) ClientConnected(cc ftpserver.ClientContext) (string, error) { return "test", nil }
func (d *testFTP) ClientDisconnected(cc ftpserver.ClientContext)              {}
func (d *testFTP) AuthUser(cc ftpserver.ClientContext, user, pass string) (ftpserver.ClientDriver, error) {
	if user != "me" || pass != "pw" {
		return nil, errors.New("wrong password")
	}
	return afero.NewBasePathFs(afero.NewOsFs(), d.root), nil
}
func (d *testFTP) GetTLSConfig() (*tls.Config, error) {
	return &tls.Config{Certificates: []tls.Certificate{d.cert}}, nil
}

func selfSigned(t *testing.T) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "ferry test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

func startFTP(t *testing.T, root string, mode ftpserver.TLSRequirement) (host string, port int) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	srv := ftpserver.NewFtpServer(&testFTP{root: root, addr: addr, tls: mode, cert: selfSigned(t)})
	if err := srv.Listen(); err != nil {
		t.Fatal(err)
	}
	go srv.Serve()
	t.Cleanup(func() { srv.Stop() })
	h, p, _ := net.SplitHostPort(addr)
	return h, atoi(p)
}

// TestFTPEndToEnd runs the same upload, browse, download and delete through
// plain FTP, FTP over TLS and implicit FTPS, against a real server.
func TestFTPEndToEnd(t *testing.T) {
	modes := []struct {
		protocol string
		tls      ftpserver.TLSRequirement
	}{
		{"ftp", ftpserver.ClearOrEncrypted},
		{"ftpes", ftpserver.MandatoryEncryption},
		{"ftps", ftpserver.ImplicitEncryption},
	}
	for _, m := range modes {
		t.Run(m.protocol, func(t *testing.T) {
			server := t.TempDir()
			host, port := startFTP(t, server, m.tls)
			a, h := remoteTestApp(t)
			conn := map[string]any{"protocol": m.protocol, "host": host, "port": port, "user": "me", "password": "pw"}

			out := call(t, h, "/api/remote/connect", conn)
			if m.protocol != "ftp" {
				// A self-signed certificate: Ferry asks once, then remembers.
				fp, _ := out["fingerprint"].(string)
				if out["needsTrust"] != true || !strings.HasPrefix(fp, "SHA256:") {
					t.Fatalf("expected a trust question, got %v", out)
				}
				conn["trust"] = fp
				b, _ := json.Marshal(conn)
				code, o := panelCall(t, h, "POST", "/api/remote/connect", string(b))
				if code != 200 {
					t.Fatalf("connect after trusting: %d %v", code, o)
				}
				out = o
			}
			home, _ := out["path"].(string)
			if home == "" {
				t.Fatalf("connect: %v", out)
			}

			local := t.TempDir()
			os.MkdirAll(filepath.Join(local, "Photos"), 0o755)
			os.WriteFile(filepath.Join(local, "Photos", "a.jpg"), []byte(strings.Repeat("a", 200000)), 0o644)
			os.WriteFile(filepath.Join(local, "notes.txt"), []byte("hello"), 0o644)
			call(t, h, "/api/transfer", map[string]any{"up": true, "localDir": local, "remoteDir": home,
				"items": []map[string]any{{"name": "Photos", "dir": true}, {"name": "notes.txt", "size": 5}}})
			for _, v := range waitTransfers(t, a) {
				if v.State != "done" {
					t.Fatalf("upload %s: %s %s", v.Name, v.State, v.Error)
				}
			}
			if got, _ := os.ReadFile(filepath.Join(server, "Photos", "a.jpg")); len(got) != 200000 {
				t.Fatalf("upload size %d", len(got))
			}

			out = call(t, h, "/api/remote/list", map[string]any{"path": home})
			if es, _ := out["entries"].([]any); len(es) != 2 {
				t.Fatalf("listing: %v", out)
			}

			dest := t.TempDir()
			call(t, h, "/api/transfer/clear", map[string]any{})
			call(t, h, "/api/transfer", map[string]any{"up": false, "localDir": dest, "remoteDir": home,
				"items": []map[string]any{{"name": "Photos", "dir": true}, {"name": "notes.txt"}}})
			for _, v := range waitTransfers(t, a) {
				if v.State != "done" {
					t.Fatalf("download %s: %s %s", v.Name, v.State, v.Error)
				}
			}
			if got, _ := os.ReadFile(filepath.Join(dest, "notes.txt")); string(got) != "hello" {
				t.Fatalf("download: %q", got)
			}

			call(t, h, "/api/remote/delete", map[string]any{"dir": home, "items": []map[string]any{{"name": "Photos", "dir": true}, {"name": "notes.txt"}}})
			if left, _ := os.ReadDir(server); len(left) != 0 {
				t.Fatalf("delete left %d entries", len(left))
			}
			call(t, h, "/api/remote/disconnect", map[string]any{})
		})
	}
}
