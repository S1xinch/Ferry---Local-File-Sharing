package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestParseSpeed(t *testing.T) {
	cases := map[string]int64{"5MB": 5 << 20, "500KB": 500 << 10, "2": 2 << 20, "1.5m": 3 << 19, "750kb/s": 750 << 10}
	for in, want := range cases {
		if got, err := parseSpeed(in); err != nil || got != want {
			t.Errorf("parseSpeed(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "fast", "-1MB", "1KB"} {
		if _, err := parseSpeed(bad); err == nil {
			t.Errorf("parseSpeed(%q) should fail", bad)
		}
	}
}

func TestSpeedLimit(t *testing.T) {
	const rate = 256 << 10 // 256 KB a second
	body := strings.Repeat("x", 3*rate/2)
	h := newLimiter(rate).limit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, body)
	}))
	srv := httptest.NewServer(h)
	defer srv.Close()
	start := time.Now()
	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	took := time.Since(start)
	if len(got) != len(body) {
		t.Fatalf("got %d bytes, want %d", len(got), len(body))
	}
	// One second of burst, then the other half second at the limit.
	if took < 400*time.Millisecond || took > 3*time.Second {
		t.Fatalf("1.5 seconds of data at the limit took %v", took)
	}
	if newLimiter(0) != nil || newLimiter(0).limit(h) == nil {
		t.Fatal("no limit should leave the handler as it is")
	}
}

func TestParseArgsLimit(t *testing.T) {
	cfg, err := parseArgs([]string{"files", ".", "--limit", "5MB"})
	if err != nil || cfg.limit != 5<<20 {
		t.Fatalf("got %d, %v", cfg.limit, err)
	}
}
