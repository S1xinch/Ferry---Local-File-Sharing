package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// Files whose errors.New messages are shown in the window, so they are
// translated too (the window capitalises the first letter).
var errorFiles = []string{"app.go", "localfiles.go", "mirror.go", "passwords.go", "remote.go",
	"remote_api.go", "removed.go", "share.go", "text.go", "transfer.go"}

// wordsInCode finds every English text that goes through the translator.
func wordsInCode(t *testing.T) map[string]bool {
	t.Helper()
	read := func(name string) string {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	goStr := `"((?:[^"\\]|\\.)*)"`
	jsStr := `(?:"((?:[^"\\]|\\.)*)"|'((?:[^'\\]|\\.)*)')`
	out := map[string]bool{}
	add := func(s string, quoted bool) {
		if quoted {
			u, err := strconv.Unquote(`"` + s + `"`)
			if err != nil {
				t.Fatalf("cannot read %q: %v", s, err)
			}
			s = u
		}
		if s != "" {
			out[s] = true
		}
	}
	for _, name := range []string{"panel.go", "ui.go"} {
		src := read(name)
		for _, m := range regexp.MustCompile(`\{\{t `+goStr).FindAllStringSubmatch(src, -1) {
			add(m[1], true)
		}
		for _, m := range regexp.MustCompile(`\bT\(`+jsStr).FindAllStringSubmatch(src, -1) {
			add(m[1]+m[2], true)
		}
		for _, m := range regexp.MustCompile(`\bTn\([^,]+, `+goStr+`, `+goStr).FindAllStringSubmatch(src, -1) {
			add(m[1], true)
			add(m[2], true)
		}
	}
	files, _ := os.ReadDir(".")
	for _, f := range files {
		name := f.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		src := read(name)
		for _, m := range regexp.MustCompile(`\btr\([^,()]+(?:\(\))?, `+goStr).FindAllStringSubmatch(src, -1) {
			add(m[1], true)
		}
		for _, m := range regexp.MustCompile(`\btrn\([^,]+, [^,]+, `+goStr+`, `+goStr).FindAllStringSubmatch(src, -1) {
			add(m[1], true)
			add(m[2], true)
		}
		for _, m := range regexp.MustCompile(`\bphrase\(`+goStr).FindAllStringSubmatch(src, -1) {
			add(m[1], true)
		}
	}
	for _, name := range errorFiles {
		for _, m := range regexp.MustCompile(`errors\.New\(`+goStr+`\)`).FindAllStringSubmatch(read(name), -1) {
			u, _ := strconv.Unquote(`"` + m[1] + `"`)
			out[cap1(u)] = true
		}
	}
	return out
}

func cap1(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func placeholders(s string) string {
	p := placeholder.FindAllString(s, -1)
	sort.Strings(p)
	return strings.Join(p, " ")
}

// TestTranslationsComplete keeps every language file in step with the
// code: nothing missing, nothing left over, and the same {parts}.
// FERRY_WORDS=1 prints what is missing as JSON, ready to translate.
func TestTranslationsComplete(t *testing.T) {
	words := wordsInCode(t)
	if len(words) < 300 {
		t.Fatalf("only found %d texts; is the search broken?", len(words))
	}
	loadLangs()
	for code, l := range langs {
		if code == "en" {
			continue
		}
		if l.Name == "" {
			t.Errorf("lang/%s.json has no @name", code)
		}
		missing := map[string]string{}
		for w := range words {
			tw, ok := l.words[w]
			if !ok {
				missing[w] = ""
				continue
			}
			if placeholders(tw) != placeholders(w) {
				t.Errorf("%s: %q has parts {%s} but its translation has {%s}", code, w, placeholders(w), placeholders(tw))
			}
		}
		for w := range l.words {
			if !words[w] {
				t.Errorf("%s: %q is no longer used", code, w)
			}
		}
		if len(missing) > 0 {
			if os.Getenv("FERRY_WORDS") != "" {
				b, _ := json.MarshalIndent(missing, "", "  ")
				fmt.Println(string(b))
			}
			t.Errorf("lang/%s.json is missing %d texts (run with FERRY_WORDS=1 to list them)", code, len(missing))
		}
	}
}

func TestTranslate(t *testing.T) {
	loadLangs()
	langs["xx"] = &langInfo{Code: "xx", Name: "Test", words: map[string]string{"{n} files": "{n} fichiers"}}
	defer delete(langs, "xx")
	if got := tr("xx", "{n} files", "n", 3); got != "3 fichiers" {
		t.Errorf("got %q", got)
	}
	if got := tr("xx", "Not translated"); got != "Not translated" {
		t.Errorf("missing text should stay English, got %q", got)
	}
	if got := trn("en", 1, "1 file", "{n} files"); got != "1 file" {
		t.Errorf("got %q", got)
	}
	if got := pickLang("", "de-DE,de;q=0.9"); got != "en" && langs["de"] == nil {
		t.Errorf("unknown language should be English, got %q", got)
	}
	if got := pickLang("en", "es-ES"); got != "en" {
		t.Errorf("the chosen language should win, got %q", got)
	}
}
