// Package level parses level files and loads the levels shipped with the game.
//
// A level file has a header of "key: value" lines, a "---" separator and the
// grid:
//
//	id: w01-l01
//	target_time: 30
//	---
//	#####
//	#S..#
//	#...#
//	#####
//
// Grid characters:
//
//	' '  void (outside the board)   '#'  wall
//	'.'  cell                       'S'  start (a plain cell)
//	'2'  double cell (crossed twice)
//	'>' '<' '^' 'v'  arrows (crossed once, only in their direction)
//	'a' 'b' 'c' 'd'  teleports: each letter used must appear exactly twice
//	'~'  ice (crossed once; the player slides across it)
//	'k'  key (crossed once; gives a key)
//	'D'  door (crossed once; needs a key, which it uses up)
//	'o'  button (crossed once; flips every gate)
//	'G' 'g'  gate, closed or open at the start (crossed once, while open)
//	'j'  jump item (crossed once; gives one jump)
//	'x'  break item (crossed once; gives one break)
//
// Short rows are padded with void. Lines starting with ';' in the header are
// comments.
//
// Header keys: id and target_time are required; hint is optional and names
// a text in the translations (e.g. "hint.arrows"), shown while playing.
package level

import (
	"bufio"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/PatrickCarriello/chomp-it/internal/game"
)

// Level is a parsed level.
type Level struct {
	// ID is stable across versions: saves refer to levels by it.
	ID string
	// TargetTime is the reference time, in seconds, for the time bonus.
	TargetTime int
	// Hint is a translation key for a tip shown while playing, or "".
	Hint  string
	Board *game.Board
	// World and Number place the level in the game ("2-5" is world 2,
	// level 5). They are set by LoadAll from the file's directory and order.
	World, Number int
}

// Name is the short display name, like "2-5".
func (l *Level) Name() string {
	if l.World == 0 {
		return l.ID
	}
	return fmt.Sprintf("%d-%d", l.World, l.Number)
}

var (
	idPattern    = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	hintPattern  = regexp.MustCompile(`^hint\.[a-z0-9_.]+$`)
	worldPattern = regexp.MustCompile(`^w([0-9]+)$`)
)

var tiles = map[rune]game.Tile{
	' ': game.Void,
	'#': game.Wall,
	'.': game.Floor,
	'S': game.Floor,
	'2': game.Double,
	'^': game.ArrowUp,
	'v': game.ArrowDown,
	'<': game.ArrowLeft,
	'>': game.ArrowRight,
	'a': game.TeleportA,
	'b': game.TeleportB,
	'c': game.TeleportC,
	'd': game.TeleportD,
	'~': game.Ice,
	'k': game.Key,
	'D': game.Door,
	'o': game.Button,
	'G': game.GateClosed,
	'g': game.GateOpen,
	'j': game.JumpItem,
	'x': game.BreakItem,
}

// Parse reads one level file. name is used only in error messages.
func Parse(name, src string) (*Level, error) {
	errf := func(line int, format string, a ...any) error {
		return fmt.Errorf("%s:%d: %s", name, line, fmt.Sprintf(format, a...))
	}

	lv := &Level{}
	sc := bufio.NewScanner(strings.NewReader(src))
	line := 0
	inGrid := false
	var grid []string
	gridLine := 0
	for sc.Scan() {
		line++
		text := strings.TrimRight(sc.Text(), "\r")
		if inGrid {
			grid = append(grid, strings.TrimRight(text, " \t"))
			continue
		}
		trimmed := strings.TrimSpace(text)
		switch {
		case trimmed == "" || strings.HasPrefix(trimmed, ";"):
			continue
		case trimmed == "---":
			inGrid = true
			gridLine = line + 1
			continue
		}
		key, value, ok := strings.Cut(trimmed, ":")
		if !ok {
			return nil, errf(line, "expected \"key: value\" or \"---\", got %q", trimmed)
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		switch key {
		case "id":
			if !idPattern.MatchString(value) {
				return nil, errf(line, "invalid id %q (use lowercase letters, digits and '-')", value)
			}
			lv.ID = value
		case "target_time":
			n, err := strconv.Atoi(value)
			if err != nil || n <= 0 {
				return nil, errf(line, "target_time must be a positive number of seconds, got %q", value)
			}
			lv.TargetTime = n
		case "hint":
			if !hintPattern.MatchString(value) {
				return nil, errf(line, "hint must be a translation key like hint.arrows, got %q", value)
			}
			lv.Hint = value
		default:
			return nil, errf(line, "unknown key %q", key)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if !inGrid {
		return nil, fmt.Errorf("%s: missing \"---\" before the grid", name)
	}
	if lv.ID == "" {
		return nil, fmt.Errorf("%s: missing id", name)
	}
	if lv.TargetTime == 0 {
		return nil, fmt.Errorf("%s: missing target_time", name)
	}

	// Drop blank lines around the grid.
	for len(grid) > 0 && grid[len(grid)-1] == "" {
		grid = grid[:len(grid)-1]
	}
	for len(grid) > 0 && grid[0] == "" {
		grid = grid[1:]
		gridLine++
	}
	if len(grid) == 0 {
		return nil, fmt.Errorf("%s: empty grid", name)
	}

	width := 0
	for _, r := range grid {
		width = max(width, len([]rune(r)))
	}
	rows := make([][]game.Tile, len(grid))
	var start game.Pos
	starts := 0
	for y, r := range grid {
		row := make([]game.Tile, width)
		for x, c := range []rune(r) {
			if c == 'S' {
				start = game.Pos{X: x, Y: y}
				starts++
			}
			t, ok := tiles[c]
			if !ok {
				return nil, errf(gridLine+y, "unknown cell %q at column %d", c, x+1)
			}
			row[x] = t
		}
		rows[y] = row
	}
	if starts != 1 {
		return nil, fmt.Errorf("%s: grid must have exactly one 'S', found %d", name, starts)
	}
	b, err := game.NewBoard(rows, start)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	lv.Board = b
	return lv, nil
}

// LoadAll parses every "*.txt" file in the world directories of fsys
// ("w01/", "w02/", ...) in path order, and checks that IDs are unique.
// Worlds must be numbered 1, 2, 3... without gaps.
func LoadAll(fsys fs.FS) ([]*Level, error) {
	var paths []string
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && path.Ext(p) == ".txt" {
			paths = append(paths, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)

	seen := map[string]string{}
	levels := make([]*Level, 0, len(paths))
	world, number := 0, 0
	for _, p := range paths {
		m := worldPattern.FindStringSubmatch(path.Dir(p))
		if m == nil {
			return nil, fmt.Errorf("%s: levels must be in a world directory like w01/", p)
		}
		w, _ := strconv.Atoi(m[1])
		switch w {
		case world:
			number++
		case world + 1:
			world, number = w, 1
		default:
			return nil, fmt.Errorf("%s: world %d follows world %d", p, w, world)
		}
		src, err := fs.ReadFile(fsys, p)
		if err != nil {
			return nil, err
		}
		lv, err := Parse(p, string(src))
		if err != nil {
			return nil, err
		}
		if other, dup := seen[lv.ID]; dup {
			return nil, fmt.Errorf("%s: id %q already used by %s", p, lv.ID, other)
		}
		seen[lv.ID] = p
		lv.World, lv.Number = world, number
		levels = append(levels, lv)
	}
	if len(levels) == 0 {
		return nil, fmt.Errorf("no levels found")
	}
	return levels, nil
}
