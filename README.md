# Chomp It!

A turn-based puzzle game for the terminal. Cross **every** cell of the board,
but plan your path: each cell turns to stone as soon as you leave it.

```
██████████
██▓▓▓▓· ██
██· ● · ██
██· · · ██
██████████
```

> Early development. See the plan (in Portuguese) in [docs/PLANO.md](docs/PLANO.md).

## Controls

| Key | Action |
|---|---|
| Arrows / `W A S D` | Move |
| `U` / `Backspace` | Undo the last move (once per attempt) |
| `R` | Restart the level |
| `Esc` | Pause (hides the board and stops the clock) |
| `Enter` | Next level, after winning |
| `Ctrl+C` | Quit at once |

Progress and settings are saved in `~/.config/chomp-it/save.json` on Linux,
`%AppData%\chomp-it\save.json` on Windows and
`~/Library/Application Support/chomp-it/save.json` on macOS.

## Build and run

Requires Go 1.24 or later.

```sh
go run ./cmd/chomp-it
```

Build for another OS with `GOOS=windows go build ./cmd/chomp-it` (or `darwin`, `linux`).

## Levels

Levels are plain text files in [levels/](levels/), one directory per world
(`w01/`, `w02/`, ...), played in file order.

```
id: w01-l01
target_time: 15
---
#####
#S..#
#...#
#####
```

`#` wall, `.` cell, `S` start, space: outside the board (max 32×20).
The `id` must never change once released: saved progress refers to it.

### Designing levels

```sh
# Play one file; R re-reads it from disk, so edit and retry. Nothing is saved.
go run ./cmd/chomp-it --play levels/w01/03.txt

# Prove levels solvable, count solutions, show one solution step by step.
go run ./tools/levelcheck                    # all levels
go run ./tools/levelcheck -show my-level.txt
```

`go test ./...` (and CI) fails if any shipped level is impossible.

## License

[MIT](LICENSE)
