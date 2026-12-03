package ui

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"

	"github.com/PatrickCarriello/chomp-it/internal/score"
)

// levelMap lists the levels of one world at a time, with the player's
// records. Only completed levels and the next one can be played.
type levelMap struct {
	app    *App
	worlds [][]int // level indexes per world
	world  int
	cursor int // position inside the world
}

// newLevelMap opens the map on the next level to beat.
func newLevelMap(a *App) *levelMap {
	v := &levelMap{app: a}
	for i, lv := range a.levels {
		w := max(lv.World, 1) - 1
		for len(v.worlds) <= w {
			v.worlds = append(v.worlds, nil)
		}
		v.worlds[w] = append(v.worlds[w], i)
	}
	v.focus(min(a.progress.FirstIncomplete(a.ids), len(a.levels)-1))
	return v
}

// focus puts the cursor on level index i.
func (v *levelMap) focus(i int) {
	for w, idx := range v.worlds {
		for c, li := range idx {
			if li == i {
				v.world, v.cursor = w, c
			}
		}
	}
}

// Column widths of the table.
const (
	colMark  = 3
	colLevel = 8
	colScore = 9
	colTime  = 13
)

func (v *levelMap) minSize() (int, int) {
	most := 0
	for _, w := range v.worlds {
		most = max(most, len(w))
	}
	return colMark + colLevel + colScore + 2*colTime + 16, most + 8
}

func (v *levelMap) draw(c *canvas) {
	a, tr := v.app, v.app.tr
	levels := v.worlds[v.world]
	tableW, _ := v.minSize()
	tableW -= 2
	x := (c.w - tableW) / 2
	y := (c.h - (len(levels) + 7)) / 2

	c.center(y, tr.T("map.title"), styleTitle)
	c.center(y+1, "◀ "+tr.T("map.world", v.world+1, len(v.worlds))+" ▶   "+
		tr.T("map.total", a.progress.TotalScore()), styleAccent)

	head := pad("", colMark) + pad(tr.T("map.col.level"), colLevel) + pad(tr.T("map.col.score"), colScore) +
		pad(tr.T("map.col.first"), colTime) + pad(tr.T("map.col.best"), colTime)
	c.text(x, y+3, head, styleHint)

	next := a.progress.FirstIncomplete(a.ids)
	for row, li := range levels {
		lv := a.levels[li]
		rec := a.progress.Record(lv.ID)
		var line string
		st := styleBase
		switch {
		case rec.Completed:
			line = pad(" ✓", colMark) + pad(lv.Name(), colLevel) + pad(fmt.Sprint(rec.BestScore), colScore) +
				pad(score.Format(rec.FirstClear()), colTime) + pad(score.Format(rec.Best()), colTime)
			if rec.NoUndo {
				line += tr.T("map.no_undo")
			}
		case li == next:
			line = pad(" ▶", colMark) + pad(lv.Name(), colLevel) + tr.T("map.next")
			st = styleAccent
		default:
			line = pad("", colMark) + pad(lv.Name(), colLevel) + tr.T("map.locked")
			st = styleDisabled
		}
		if row == v.cursor {
			st = styleSelected
		}
		c.text(x, y+4+row, pad(line, tableW), st)
	}
	c.center(y+5+len(levels), tr.T("map.hint"), styleHint)
}

func (v *levelMap) key(ev *tcell.EventKey) {
	levels := v.worlds[v.world]
	switch {
	case isBack(ev):
		v.app.show(newMainMenu(v.app))
	case isUp(ev):
		v.cursor = (v.cursor + len(levels) - 1) % len(levels)
	case isDown(ev):
		v.cursor = (v.cursor + 1) % len(levels)
	case isLeft(ev):
		v.switchWorld(-1)
	case isRight(ev):
		v.switchWorld(1)
	case isConfirm(ev):
		if i := levels[v.cursor]; v.app.progress.Unlocked(v.app.ids, i) {
			v.app.play(i)
		}
	}
}

func (v *levelMap) switchWorld(step int) {
	n := len(v.worlds)
	v.world = ((v.world+step)%n + n) % n
	v.cursor = min(v.cursor, len(v.worlds[v.world])-1)
}

// pad left-aligns s in a field n columns wide.
func pad(s string, n int) string {
	if w := width(s); w < n {
		return s + strings.Repeat(" ", n-w)
	}
	return s + " " // too long: keep the columns apart
}
