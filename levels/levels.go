// Package levels embeds the level files shipped with the game, one directory
// per world (w01/, w02/, ...). New levels are always appended at the end, and
// each keeps its id forever, so old saves stay valid.
package levels

import "embed"

// FS holds every world directory and its level files.
//
//go:embed w*/*.txt
var FS embed.FS
