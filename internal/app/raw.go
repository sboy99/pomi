package app

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/term"
)

// terminal abstracts raw-mode control so restoration can be tested.
type terminal struct {
	isTerminal func() bool
	// makeRaw switches to raw mode and returns the function that undoes it.
	makeRaw func() (restore func() error, err error)
}

// fileTerminal controls the terminal behind f.
func fileTerminal(f *os.File) terminal {
	fd := int(f.Fd())
	return terminal{
		isTerminal: func() bool { return term.IsTerminal(fd) },
		makeRaw: func() (func() error, error) {
			old, err := term.MakeRaw(fd)
			if err != nil {
				return nil, err
			}
			return func() error { return term.Restore(fd, old) }, nil
		},
	}
}

// withRaw runs run with the terminal in raw mode and restores it on every
// path, including errors and panics. Without a terminal it just runs run.
func withRaw(t terminal, run func() error) (err error) {
	if !t.isTerminal() {
		return run()
	}
	restore, rawErr := t.makeRaw()
	if rawErr != nil {
		return fmt.Errorf("enter raw mode: %w", rawErr)
	}
	defer func() {
		if restoreErr := restore(); restoreErr != nil {
			err = errors.Join(err, fmt.Errorf("restore terminal: %w", restoreErr))
		}
	}()
	return run()
}
