package menubar

// Controller is what the menu asks of the daemon. Start, Pause, Resume and
// Skip report failure; Quit stops any session and ends the daemon.
type Controller interface {
	// Start begins a session with the default preset.
	Start() error
	// Pause pauses the running session.
	Pause() error
	// Resume resumes the paused session.
	Resume() error
	// Skip skips to the next phase.
	Skip() error
	// Quit stops any session and ends the daemon.
	Quit()
}
