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

## Install

With a package manager:

```sh
brew install PatrickCarriello/tap/chomp-it                                  # macOS
scoop bucket add chomp-it https://github.com/PatrickCarriello/scoop-bucket  # Windows
scoop install chomp-it
```

On Linux, use the `.deb`, the AppImage or the `.tar.gz` below. Homebrew
works on Linux too, for those who already use it.

Or download the file for your system from the
[latest release](https://github.com/PatrickCarriello/chomp-it/releases/latest)
(`amd64` is for most PCs, `arm64` for ARM machines such as Apple Silicon Macs):

| System | File | How |
|---|---|---|
| Debian, Ubuntu | `chomp-it_<version>_amd64.deb` | `sudo apt install ./chomp-it_<version>_amd64.deb`, then run `chomp-it` |
| Any Linux | `chomp-it_<version>_linux_x86_64.AppImage` | `chmod +x` it and run it from a terminal |
| Linux | `chomp-it_<version>_linux_amd64.tar.gz` | extract it and run `./chomp-it` |
| macOS | `chomp-it_<version>_darwin_arm64.tar.gz` | extract it and run `./chomp-it` in Terminal |
| Windows | `chomp-it_<version>_windows_amd64.zip` | extract it and run `chomp-it.exe` in Windows Terminal or PowerShell |

The binaries are not signed: on macOS, if the system refuses to open it, run
`xattr -d com.apple.quarantine chomp-it` once; on Windows, SmartScreen may ask
you to confirm ("More info", then "Run anyway"). `checksums.txt` lists the
SHA-256 of every file.

## Controls

| Key | Action |
|---|---|
| Arrows / `W A S D` | Move |
| `Space` (or `F` / `Z`, see Options), then a direction | Use a power (jump or break); press it again to switch to the other power held; `Esc` cancels |
| `U` / `Backspace` | Undo the last move (once per attempt) |
| `R` | Restart the level |
| `Esc` | Pause (hides the board and stops the clock) |
| `Enter` | Next level, after winning |
| `Ctrl+C` | Quit at once |

**Help** (in the main menu and the pause menu) shows what each kind of cell does,
for the ones you have met so far.

The game speaks English, Chinese (simplified), Hindi, Spanish, French, German,
Bengali, Portuguese, Russian and Japanese. It follows `LANG` (or the Windows
display language); change it in Options.

Options also has three colour themes: for a dark terminal background (the
default), for a light one (such as the default macOS Terminal), and without
colours. The game uses no colours when `NO_COLOR` is set, and the closest ones
on terminals with only 16 colours.

Progress and settings are saved in `~/.config/chomp-it/save.json` on Linux,
`%AppData%\chomp-it\save.json` on Windows and
`~/Library/Application Support/chomp-it/save.json` on macOS.
`chomp-it --reset-progress` erases the progress of every level, after asking,
and keeps the settings.

The manual page, [docs/chomp-it.6](docs/chomp-it.6), covers the rules,
controls, files and options; read it with `man ./docs/chomp-it.6`.

## Build and run

Requires Go 1.24 or later.

```sh
go run ./cmd/chomp-it
```

Build for another OS with `GOOS=windows go build ./cmd/chomp-it` (or `darwin`, `linux`).

### Releases

Releases are built by [GoReleaser](https://goreleaser.com) from
[.goreleaser.yaml](.goreleaser.yaml): binaries for Linux, macOS and Windows
(`amd64` and `arm64`), `.deb` packages and AppImages
([packaging/appimage.sh](packaging/appimage.sh)). CI builds them all on every
pull request (the `packages` artifact) without publishing them. Pushing a tag
publishes a GitHub release, with a signed `checksums.txt`, and can also publish
to Homebrew, Scoop and winget: see [docs/RELEASING.md](docs/RELEASING.md).
[debian/](debian/) builds the Debian package; [docs/DEBIAN.md](docs/DEBIAN.md)
explains the way into Debian and Ubuntu.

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

| Char | Cell |
|---|---|
| `.` | cell: cross it once |
| `S` | start (a plain cell) |
| `2` | double cell: cross it twice |
| `>` `<` `^` `v` | arrow: cross it once, only in its direction |
| `a` `b` `c` `d` | teleport: each letter used appears twice; entering one lands on the other, crossing both |
| `k` | key: cross it once to pick up a key |
| `D` | door: cross it once, holding a key, which it uses up |
| `o` | button: cross it once; it flips every gate (closed ones open, open ones close) |
| `G` `g` | gate, closed or open at the start: cross it once, while it is open |
| `j` | jump item: cross it once to get a jump (over the next cell, landing on the one after it) |
| `x` | break item: cross it once to get a break (step onto a neighbouring stone; it stays stone) |
| `~` | ice: cross it once; you keep sliding the same way until the next cell can't be entered or you reach a cell that isn't ice |
| `#` | wall |
| space | outside the board |

Boards are at most 32×20. Optional `hint: hint.<name>` shows a translated tip
above the board (texts in `internal/i18n/locales/`).
The `id` must never change once released: saved progress refers to it.

`target_time` (seconds) is the time under which a win earns a time bonus. It
comes from the level's difficulty, measured along one solution: a second per
move, plus 2.5 s per *decision* (a move where some other move would lose),
rounded up to 5 s. Tests fail if a level's value is not that;
`go run ./tools/levelcheck -fix-targets` rewrites it, and `levelgen` already
prints it for its drafts.

### Designing levels

```sh
# Play one file; R re-reads it from disk, so edit and retry. Nothing is saved.
go run ./cmd/chomp-it --play levels/w01/03.txt

# Prove levels solvable, count solutions, measure the difficulty (moves and
# decisions), check target times, show one solution step by step.
go run ./tools/levelcheck                    # all levels
go run ./tools/levelcheck -show my-level.txt
go run ./tools/levelcheck -fix-targets       # rewrite wrong target times

# Propose drafts (always solvable), hardest first, to pick from and polish.
go run ./tools/levelgen -w 7 -h 6 -n 3
go run ./tools/levelgen -w 6 -h 5 -arrows 2 -n 3
go run ./tools/levelgen -w 5 -h 5 -doubles 1 -n 3
go run ./tools/levelgen -w 7 -h 6 -teleports 2 -fill 0.65 -n 3
go run ./tools/levelgen -w 7 -h 6 -ice 6 -n 3
go run ./tools/levelgen -w 7 -h 6 -keys 2 -n 3
go run ./tools/levelgen -w 7 -h 6 -buttons 2 -gates 3 -n 3
go run ./tools/levelgen -w 7 -h 6 -jumps 2 -n 3
go run ./tools/levelgen -w 7 -h 6 -breaks 2 -fill 0.55 -max-fill 0.65 -n 3
```

A lower `-fill` leaves more inner walls, which usually means fewer solutions
(harder levels). With breaks the walk never gets stuck, so cap it with
`-max-fill`. The generator uses every CPU; on large boards, lower
`-tries` or `-max-nodes` to keep it quick.

`go test ./...` (and CI) fails if any shipped level is impossible.

## License

[MIT](LICENSE)
