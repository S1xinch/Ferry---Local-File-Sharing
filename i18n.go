package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"path"
	"regexp"
	"sort"
	"strings"
	"sync"

	"golang.org/x/text/language"
)

// Ferry's text is written in English in the code, and the English itself is
// the key: templates say {{t "Start sharing"}}, the window's JavaScript says
// T("Start sharing"). Each file in lang/ maps the English to one language.
// Anything missing falls back to English, so a new string never shows up
// blank. Parts that change are written {name} and filled in when shown.

//go:embed lang/*.json
var langFiles embed.FS

type langInfo struct {
	Code, Name string // "es", "Español"
	words      map[string]string
}

var (
	langOnce sync.Once
	langs    map[string]*langInfo
	langTags []language.Tag
	langList []*langInfo // English first, then by code
)

func loadLangs() {
	langOnce.Do(func() {
		langs = map[string]*langInfo{"en": {Code: "en", Name: "English", words: map[string]string{}}}
		entries, _ := langFiles.ReadDir("lang")
		for _, e := range entries {
			b, err := langFiles.ReadFile("lang/" + e.Name())
			if err != nil {
				continue
			}
			var words map[string]string
			if json.Unmarshal(b, &words) != nil {
				panic("lang/" + e.Name() + " is not valid JSON")
			}
			code := strings.TrimSuffix(e.Name(), path.Ext(e.Name()))
			name := words["@name"]
			delete(words, "@name")
			langs[code] = &langInfo{Code: code, Name: name, words: words}
		}
		langTags = []language.Tag{language.English}
		langList = []*langInfo{langs["en"]}
		var codes []string
		for c := range langs {
			if c != "en" {
				codes = append(codes, c)
			}
		}
		sort.Strings(codes)
		for _, c := range codes {
			langTags = append(langTags, language.Make(c))
			langList = append(langList, langs[c])
		}
	})
}

var langMatcherOnce sync.Once
var langMatcher language.Matcher

// pickLang chooses the language for a page: the one chosen in Settings, or
// else the best match for the browser's (or the computer's) languages.
func pickLang(chosen, acceptLanguage string) string {
	loadLangs()
	if _, ok := langs[chosen]; ok {
		return chosen
	}
	langMatcherOnce.Do(func() { langMatcher = language.NewMatcher(langTags) })
	tags, _, _ := language.ParseAcceptLanguage(acceptLanguage)
	_, i, conf := langMatcher.Match(tags...)
	if conf == language.No {
		return "en"
	}
	return langList[i].Code
}

var placeholder = regexp.MustCompile(`\{[a-z]+\}`)

// tr translates English text into lang and fills in {name} parts from
// pairs of arguments: tr("es", "{n} files", "n", 3).
func tr(lang, text string, args ...any) string {
	loadLangs()
	out := text
	if l := langs[lang]; l != nil {
		if w := l.words[text]; w != "" {
			out = w
		}
	}
	for i := 0; i+1 < len(args); i += 2 {
		out = strings.ReplaceAll(out, "{"+fmt.Sprint(args[i])+"}", fmt.Sprint(args[i+1]))
	}
	return out
}

var (
	langPagesMu sync.Mutex
	langPages   = map[string]*template.Template{}
)

// pagesFor is the page templates with {{t}} speaking lang.
func pagesFor(lang string) *template.Template {
	langPagesMu.Lock()
	defer langPagesMu.Unlock()
	if p := langPages[lang]; p != nil {
		return p
	}
	p := template.Must(pages.Clone()).Funcs(template.FuncMap{
		"t":    func(text string, args ...any) string { return tr(lang, text, args...) },
		"lang": func() string { return lang },
		"words": func() map[string]string {
			loadLangs()
			if l := langs[lang]; l != nil && lang != "en" {
				return l.words
			}
			return map[string]string{}
		},
	})
	langPages[lang] = p
	return p
}

// pageFuncs are placeholders so the templates parse; pagesFor swaps in the
// real ones for each language.
var pageFuncs = template.FuncMap{
	"t":     func(text string, args ...any) string { return tr("en", text, args...) },
	"lang":  func() string { return "en" },
	"words": func() map[string]string { return map[string]string{} },
}

// languagesView is the list for the Language choice in Settings.
func languagesView() []map[string]string {
	loadLangs()
	out := []map[string]string{}
	for _, l := range langList {
		out = append(out, map[string]string{"code": l.Code, "name": l.Name})
	}
	return out
}

func acceptLang(r *http.Request) string {
	if r == nil {
		return ""
	}
	return r.Header.Get("Accept-Language")
}

// phrase marks English text that is translated later, where it is stored
// before the language is known (see TestTranslationsComplete).
func phrase(s string) string { return s }
