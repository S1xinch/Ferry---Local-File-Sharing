package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestListShowsPreviews(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "pic.jpg"), []byte("not really a jpeg"), 0o600)
	os.WriteFile(filepath.Join(dir, "notes.pdf"), []byte("%PDF"), 0o600)
	os.Mkdir(filepath.Join(dir, "Holiday"), 0o755)

	fsh, err := newFileShare(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	// Close the folder before the test removes it; Windows refuses to delete
	// a folder that is still open.
	t.Cleanup(func() { fsh.root.Close() })
	rec := httptest.NewRecorder()
	fsh.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	body := rec.Body.String()

	for _, want := range []string{`<img src="pic.jpg?thumb"`, `class="tile">PDF<`, `class="tile dir">Folder<`} {
		if !strings.Contains(body, want) {
			t.Errorf("listing is missing %q", want)
		}
	}
}

func TestBadge(t *testing.T) {
	if got := badge(".pdf"); got != "PDF" {
		t.Errorf("badge(.pdf) = %q", got)
	}
	if got := badge(""); got != "FILE" {
		t.Errorf("badge(empty) = %q", got)
	}
	if got := badge(".toolongext"); got != "FILE" {
		t.Errorf("badge(long) = %q", got)
	}
}

func TestDropBoxHidesTheFolder(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "secret.txt"), []byte("private"), 0o600)
	os.Mkdir(filepath.Join(dir, "sub"), 0o755)
	fsh, err := newFileShare(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { fsh.root.Close() })
	fsh.dropOnly = true

	get := func(target string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		fsh.ServeHTTP(w, httptest.NewRequest("GET", target, nil))
		return w
	}
	page := get("/")
	if page.Code != 200 || !strings.Contains(page.Body.String(), `id="drop"`) {
		t.Fatalf("drop page: %d", page.Code)
	}
	for _, target := range []string{"/", "/?zip", "/?manifest"} {
		if body := get(target).Body.String(); strings.Contains(body, "secret") {
			t.Errorf("%s shows what is in the folder", target)
		}
	}
	for _, target := range []string{"/secret.txt", "/secret.txt?dl", "/sub/", "/sub/?zip"} {
		if code := get(target).Code; code != 404 {
			t.Errorf("%s: got %d, want 404", target, code)
		}
	}

	send := func(target, name string) *httptest.ResponseRecorder {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		fw, _ := mw.CreateFormFile("files", name)
		fw.Write([]byte("from a phone"))
		mw.Close()
		r := httptest.NewRequest("POST", target, &body)
		r.Header.Set("Content-Type", mw.FormDataContentType())
		w := httptest.NewRecorder()
		fsh.ServeHTTP(w, r)
		return w
	}
	if w := send("/", "secret.txt"); w.Code != 303 || w.Header().Get("Location") != "/?done=1" {
		t.Fatalf("upload: %d %q", w.Code, w.Header().Get("Location"))
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "secret.txt")); string(b) != "private" {
		t.Fatal("an upload replaced a file already in the folder")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "secret (1).txt")); string(b) != "from a phone" {
		t.Fatal("upload was not saved next to the existing file")
	}
	if w := send("/sub/", "x.txt"); w.Code != 404 {
		t.Errorf("upload into a subfolder: got %d, want 404", w.Code)
	}
	if !strings.Contains(get("/?done=1").Body.String(), "1 file uploaded.") {
		t.Error("no thank you after uploading")
	}
}

func TestDoneNotice(t *testing.T) {
	cases := map[string]string{"": "", "1": "1 file uploaded.", "3": "3 files uploaded.", "<b>": "", "-2": ""}
	for q, want := range cases {
		r := httptest.NewRequest("GET", "/?done="+url.QueryEscape(q), nil)
		if got := doneNotice(r); got != want {
			t.Errorf("done=%q: got %q, want %q", q, got, want)
		}
	}
}

func TestPhotoFoldersStartAsAGrid(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a.jpg", "b.jpg", "c.png", "d.webp", "notes.txt"} {
		os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o600)
	}
	fsh, err := newFileShare(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { fsh.root.Close() })
	rec := httptest.NewRecorder()
	fsh.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	body := rec.Body.String()
	for _, want := range []string{`data-view="grid"`, `rel="manifest" href="/__ferry/manifest.json"`, `rel="apple-touch-icon"`, `Send files</span>`} {
		if !strings.Contains(body, want) {
			t.Errorf("listing is missing %q", want)
		}
	}
	os.WriteFile(filepath.Join(dir, "more.txt"), []byte("x"), 0o600)
	os.WriteFile(filepath.Join(dir, "most.txt"), []byte("x"), 0o600)
	os.WriteFile(filepath.Join(dir, "extra.txt"), []byte("x"), 0o600)
	rec = httptest.NewRecorder()
	fsh.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if !strings.Contains(rec.Body.String(), `data-view="list"`) {
		t.Error("a folder of mostly other files should start as a list")
	}
}

func TestHomeScreenIcon(t *testing.T) {
	rec := httptest.NewRecorder()
	serveTouchIcon(rec, httptest.NewRequest("GET", "/__ferry/icon.png", nil))
	if !bytes.HasPrefix(rec.Body.Bytes(), []byte("\x89PNG")) {
		t.Fatal("icon is not a PNG")
	}
	rec = httptest.NewRecorder()
	serveManifest(rec, httptest.NewRequest("GET", "/__ferry/manifest.json", nil))
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil || m["name"] != "Ferry" {
		t.Fatalf("manifest: %v %s", err, rec.Body.String())
	}
}

func TestListShowsDatesForSorting(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "old.txt"), []byte("x"), 0o600)
	old := time.Date(2020, 5, 1, 9, 30, 0, 0, time.Local)
	os.Chtimes(filepath.Join(dir, "old.txt"), old, old)
	os.WriteFile(filepath.Join(dir, "new.txt"), []byte("x"), 0o600)
	fsh, err := newFileShare(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { fsh.root.Close() })
	rec := httptest.NewRecorder()
	fsh.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	body := rec.Body.String()
	for _, want := range []string{`id="sort"`, `data-key="modified"`, "1 May 2020 09:30", fmt.Sprintf(`data-modified="%d"`, old.Unix())} {
		if !strings.Contains(body, want) {
			t.Errorf("listing is missing %q", want)
		}
	}

	// Windows and Mac always know when a file was added; Linux depends on the
	// file system. Mac moves the birth time back when the modified time is set
	// earlier than it (as Finder shows too), so check a file left alone.
	f, err := os.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	info, err := os.Lstat(filepath.Join(dir, "new.txt"))
	if err != nil {
		t.Fatal(err)
	}
	when, ok := added(f, info)
	if !ok {
		if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
			t.Fatal("no added time")
		}
		t.Skip("this file system does not keep an added time")
	}
	if time.Since(when) > time.Hour {
		t.Errorf("added time %v should be now", when)
	}
	if !strings.Contains(body, `data-key="added"`) || !strings.Contains(body, `value="-added"`) {
		t.Error("listing should offer sorting by date added")
	}
}
