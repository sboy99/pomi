package sound

import "embed"

// assets holds the bundled WAV files.
//
//go:embed assets/*.wav
var assets embed.FS

const assetsDir = "assets/"
