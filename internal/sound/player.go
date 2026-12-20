package sound

import (
	"io"
	"os"
	"os/exec"
)

// Player starts a sound and returns without waiting for it to finish.
type Player interface {
	Play(Sound) error
}

// runner launches a process without waiting for it to exit.
type runner interface {
	Start(name string, args ...string) error
}

// lookPath finds executables; tests replace it.
var lookPath = exec.LookPath

// NewPlayer returns the best player for this OS, falling back to the terminal
// bell on stderr when no system player is available.
func NewPlayer(lib *Library) Player { return newPlayer(lib, execRunner{}, os.Stderr) }

func newPlayer(lib *Library, run runner, fallback io.Writer) Player {
	if p, ok := newSystemPlayer(lib, run); ok {
		return p
	}
	return beepPlayer{w: fallback}
}
