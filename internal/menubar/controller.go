package menubar

import "github.com/sboy99/pomi/internal/machine"

// Controller is what the menu can ask of the daemon. Methods that can fail
// return the error; MenuBar logs it and never shows a dialog.
type Controller interface {
	// Start begins a session with preset p.
	Start(p machine.Preset) error
	// Pause pauses the running session.
	Pause() error
	// Resume resumes the paused session.
	Resume() error
	// Skip skips to the next phase.
	Skip() error
	// Stop ends the session; the daemon and the menu bar stay.
	Stop() error
	// Muted reports whether sounds are off.
	Muted() bool
	// SetMuted turns sounds off (true) or on (false) until the daemon exits.
	SetMuted(on bool)
	// Notify reports whether desktop notifications are on.
	Notify() bool
	// SetNotify turns desktop notifications on or off until the daemon exits.
	SetNotify(on bool)
	// OpenDocs opens the project page in the browser.
	OpenDocs() error
	// Quit stops any session and ends the daemon.
	Quit()
}
