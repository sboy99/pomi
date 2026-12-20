package sound

import "fmt"

// commandPlayer plays sounds by running an external command on the file path.
type commandPlayer struct {
	lib  *Library
	run  runner
	name string
	args []string
}

// Play resolves s to a file and starts the command with the file path appended
// to its arguments. It returns as soon as the process starts.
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
