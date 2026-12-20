package machine

import "errors"

var (
	// ErrInvalidSettings is wrapped by errors from Settings.Validate.
	ErrInvalidSettings = errors.New("invalid settings")
	// ErrNotRunning is returned by commands sent while no session is running.
	ErrNotRunning = errors.New("machine not running")
	// ErrAlreadyPaused is returned when pausing a paused session.
	ErrAlreadyPaused = errors.New("already paused")
	// ErrNotPaused is returned when resuming a session that is not paused.
	ErrNotPaused = errors.New("not paused")
	// ErrAlreadyRunning is returned when Run is called while a session is running.
	ErrAlreadyRunning = errors.New("machine already running")
)
