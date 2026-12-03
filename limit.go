package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// A speed limit for a whole share: one bucket shared by every visitor, so
// sharing does not slow down the rest of the home internet. Downloads and
// uploads both draw from it.

const limitChunk = 32 << 10 // bytes sent between waits, so the pace is smooth

type limiter struct {
	mu     sync.Mutex
	rate   float64 // bytes per second
	tokens float64
	last   time.Time
}

func newLimiter(bytesPerSec int64) *limiter {
	if bytesPerSec <= 0 {
		return nil
	}
	return &limiter{rate: float64(bytesPerSec), tokens: float64(bytesPerSec), last: time.Now()}
}

// wait blocks until n bytes may pass, or ctx ends.
func (l *limiter) wait(ctx context.Context, n int) error {
	l.mu.Lock()
	now := time.Now()
	l.tokens += now.Sub(l.last).Seconds() * l.rate
	if l.tokens > l.rate { // at most one second of burst
		l.tokens = l.rate
	}
	l.last = now
	l.tokens -= float64(n)
	short := l.tokens
	l.mu.Unlock()
	if short >= 0 {
		return nil
	}
	t := time.NewTimer(time.Duration(-short / l.rate * float64(time.Second)))
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// limit wraps a handler so its responses and request bodies keep to l.
func (l *limiter) limit(next http.Handler) http.Handler {
	if l == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil {
			r.Body = &limitedBody{ReadCloser: r.Body, l: l, ctx: r.Context()}
		}
		next.ServeHTTP(&limitedWriter{ResponseWriter: w, l: l, ctx: r.Context()}, r)
	})
}

type limitedWriter struct {
	http.ResponseWriter
	l   *limiter
	ctx context.Context
}

func (w *limitedWriter) Write(b []byte) (int, error) {
	done := 0
	for len(b) > 0 {
		n := min(len(b), limitChunk)
		if err := w.l.wait(w.ctx, n); err != nil {
			return done, err
		}
		m, err := w.ResponseWriter.Write(b[:n])
		done += m
		if err != nil {
			return done, err
		}
		b = b[n:]
	}
	return done, nil
}

// Unwrap lets http.ResponseController reach Flush and Hijack underneath, which
// the website proxy needs for live updates and websockets.
func (w *limitedWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *limitedWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

type limitedBody struct {
	io.ReadCloser
	l   *limiter
	ctx context.Context
}

func (b *limitedBody) Read(p []byte) (int, error) {
	if len(p) > limitChunk {
		p = p[:limitChunk]
	}
	n, err := b.ReadCloser.Read(p)
	if n > 0 {
		if werr := b.l.wait(b.ctx, n); werr != nil && err == nil {
			err = werr
		}
	}
	return n, err
}

// parseSpeed reads a speed like "5MB", "500KB" or "2" (megabytes) per second.
func parseSpeed(s string) (int64, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	s = strings.TrimSuffix(strings.TrimSuffix(s, "/S"), "PS")
	mult := float64(1 << 20)
	switch {
	case strings.HasSuffix(s, "KB"):
		mult, s = 1<<10, strings.TrimSuffix(s, "KB")
	case strings.HasSuffix(s, "MB"):
		s = strings.TrimSuffix(s, "MB")
	case strings.HasSuffix(s, "K"):
		mult, s = 1<<10, strings.TrimSuffix(s, "K")
	case strings.HasSuffix(s, "M"):
		s = strings.TrimSuffix(s, "M")
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || f <= 0 || f*mult < 16<<10 {
		return 0, errors.New("--limit needs a speed of at least 16KB, like 500KB or 5MB (per second)")
	}
	return int64(f * mult), nil
}
