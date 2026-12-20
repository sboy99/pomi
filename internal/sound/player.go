package sound

import (
	"fmt"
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

// execRunner starts real processes and reaps them in the background.
type execRunner struct{}

func (execRunner) Start(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// commandPlayer plays sounds by running an external command on the file path.
type commandPlayer struct {
	lib  *Library
	run  runner
	name string
	args []string
}

func (p commandPlayer) Play(s Sound) error {
	path, err := p.lib.Path(s)
	if err != nil {
		return err
	}
	args := append(append([]string{}, p.args...), path)
	if err := p.run.Start(p.name, args...); err != nil {
		return fmt.Errorf("start %s: %w", p.name, err)
	}
	return nil
}

// beepPlayer rings the terminal bell and ignores which sound was requested.
type beepPlayer struct{ w io.Writer }

func (p beepPlayer) Play(Sound) error {
	_, err := io.WriteString(p.w, "\a")
	return err
}

// NewPlayer returns the best player for this OS, falling back to the terminal
// bell on stderr when no system player is available.
func NewPlayer(lib *Library) Player { return newPlayer(lib, execRunner{}, os.Stderr) }

func newPlayer(lib *Library, run runner, fallback io.Writer) Player {
	if p, ok := newSystemPlayer(lib, run); ok {
		return p
	}
	return beepPlayer{w: fallback}
}
