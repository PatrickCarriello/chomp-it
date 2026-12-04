package ui

import (
	"regexp"
	"testing"
	"time"

	"github.com/PatrickCarriello/chomp-it/internal/i18n"
	"github.com/PatrickCarriello/chomp-it/internal/level"
	"github.com/PatrickCarriello/chomp-it/internal/save"
	"github.com/PatrickCarriello/chomp-it/levels"
)

// The game must fit an 80x26 terminal in every language.
const (
	termW = 80
	termH = 26
)

var verbs = regexp.MustCompile(`%[a-z]`)

// widest fills the verbs of a text with long sample values and measures it.
func widest(tr *i18n.Catalog, key string) int {
	s := tr.T(key)
	s = verbs.ReplaceAllStringFunc(s, func(v string) string {
		if v == "%d" {
			return "9999"
		}
		return "XXXXXXXXXX"
	})
	return width(s)
}

func TestTextsFit(t *testing.T) {
	limits := map[string]int{
		// Table cells: each must leave a column of space.
		"map.col.level": colLevel - 1,
		"map.col.score": colScore - 1,
		"map.col.first": colTime - 1,
		"map.col.best":  colTime - 1,
		"map.no_undo":   16 - 2,
		"map.next":      colScore + 2*colTime + 16 - 2,
		"map.locked":    colScore + 2*colTime + 16 - 2,
	}
	for _, lang := range i18n.Available() {
		tr := i18n.New(lang)
		for _, key := range i18n.Keys() {
			limit, ok := limits[key]
			if !ok {
				limit = termW - 2
			}
			if w := widest(tr, key); w > limit {
				t.Errorf("%s: %q is %d columns wide, max %d: %s", lang, key, w, limit, tr.T(key))
			}
		}
	}
}

// Every shipped level, every screen, in every language, fits the terminal.
func TestScreensFit(t *testing.T) {
	lvs, err := level.LoadAll(levels.FS)
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range i18n.Available() {
		p := save.New()
		p.Settings.Language = lang
		f := &fixture{t: t}
		app := NewApp(lvs, p, f, func() time.Time { return f.clock })
		views := []view{newMainMenu(app), newLevelMap(app), &options{app: app},
			newConfirm(app, "confirm.new_game", nil, nil),
			&help{app: app, entries: legend(), more: true}} // every element met
		for i := range lvs {
			views = append(views, newPlayView(app, i))
		}
		for _, v := range views {
			if w, h := v.minSize(); w > termW || h > termH {
				t.Errorf("%s: %T needs %dx%d", lang, v, w, h)
			}
		}
	}
}
