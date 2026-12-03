// Package i18n holds the game's texts in every supported language.
//
// Each language is a flat JSON file in locales/ mapping keys such as
// "menu.new_game" to text; texts may hold fmt verbs (%d, %s). English is the
// reference: every other language must have exactly its keys.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"sort"
	"strings"
)

// Fallback is the language used when the wanted one is not available.
const Fallback = "en"

//go:embed locales/*.json
var files embed.FS

var catalogs = map[string]map[string]string{}

func init() {
	entries, err := files.ReadDir("locales")
	if err != nil {
		panic(err)
	}
	for _, e := range entries {
		data, err := files.ReadFile("locales/" + e.Name())
		if err != nil {
			panic(err)
		}
		var m map[string]string
		if err := json.Unmarshal(data, &m); err != nil {
			panic(fmt.Sprintf("i18n: %s: %v", e.Name(), err))
		}
		catalogs[strings.TrimSuffix(e.Name(), path.Ext(e.Name()))] = m
	}
}

// Available returns the codes of every language, sorted.
func Available() []string {
	codes := make([]string, 0, len(catalogs))
	for c := range catalogs {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	return codes
}

// Catalog translates keys into one language.
type Catalog struct {
	lang string
	m    map[string]string
}

// New returns the catalog for lang, or for Fallback if lang is not available.
func New(lang string) *Catalog {
	if m, ok := catalogs[lang]; ok {
		return &Catalog{lang, m}
	}
	return &Catalog{Fallback, catalogs[Fallback]}
}

// Lang returns the catalog's language code.
func (c *Catalog) Lang() string { return c.lang }

// T returns the text for key, formatted with args. A missing key falls back
// to English, then to the key itself, so a gap never hides a whole label.
func (c *Catalog) T(key string, args ...any) string {
	s, ok := c.m[key]
	if !ok {
		if s, ok = catalogs[Fallback][key]; !ok {
			s = key
		}
	}
	if len(args) > 0 {
		return fmt.Sprintf(s, args...)
	}
	return s
}

// Has reports whether key is defined (in English, which every language must
// match).
func Has(key string) bool {
	_, ok := catalogs[Fallback][key]
	return ok
}

// Detect returns the supported language named by the environment
// (LC_ALL, LC_MESSAGES, LANG, as on Unix: "pt_BR.UTF-8" means "pt"), or
// Fallback.
func Detect() string {
	for _, v := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		val := os.Getenv(v)
		if val == "" {
			continue
		}
		code := strings.ToLower(val)
		if i := strings.IndexAny(code, "_.@-"); i >= 0 {
			code = code[:i]
		}
		if _, ok := catalogs[code]; ok {
			return code
		}
		return Fallback // the first variable set wins, as in POSIX
	}
	return Fallback
}
