package main

import (
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestRememberPassword(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the test SFTP server does not serve Windows paths")
	}
	keyring.MockInit() // an in-memory password store, nothing touches the real one
	server := t.TempDir()
	addr, _ := startSFTP(t, server)
	host, port, _ := net.SplitHostPort(addr)
	a, h := remoteTestApp(t)
	conn := map[string]any{"protocol": "sftp", "host": host, "port": atoi(port), "user": "me", "password": "pw", "remember": true}
	out := call(t, h, "/api/remote/connect", conn)
	conn["trust"] = out["fingerprint"]
	call(t, h, "/api/remote/connect", conn)
	key := "sftp://me@" + net.JoinHostPort(host, port)
	if got, _ := keyring.Get(keyringService, key); got != "pw" {
		t.Fatalf("password not in the store: %q", got)
	}
	recent, _ := os.ReadFile(filepath.Join(a.dir, "connections.json"))
	if strings.Contains(string(recent), `"pw"`) || !strings.Contains(strings.ReplaceAll(string(recent), " ", ""), `"saved":true`) {
		t.Fatalf("connections.json: %s", recent)
	}
	call(t, h, "/api/remote/disconnect", map[string]any{})

	// No password typed: the saved one is used.
	call(t, h, "/api/remote/connect", map[string]any{"protocol": "sftp", "host": host, "port": atoi(port), "user": "me"})
	call(t, h, "/api/remote/disconnect", map[string]any{})

	// A saved password that stopped working is forgotten.
	keyring.Set(keyringService, key, "old")
	b, _ := json.Marshal(map[string]any{"protocol": "sftp", "host": host, "port": atoi(port), "user": "me"})
	code, o := panelCall(t, h, "POST", "/api/remote/connect", string(b))
	if code != 400 || !strings.Contains(o["error"].(string), "saved password did not work") {
		t.Fatalf("stale password: %d %v", code, o)
	}
	if _, err := keyring.Get(keyringService, key); err == nil {
		t.Fatal("the stale password is still saved")
	}

	// Forget removes it from the store too.
	conn["remember"] = true
	call(t, h, "/api/remote/connect", conn)
	call(t, h, "/api/remote/forget", map[string]any{"key": key})
	if _, err := keyring.Get(keyringService, key); err == nil {
		t.Fatal("Forget left the password in the store")
	}
}
