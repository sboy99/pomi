package menubar

import "github.com/sboy99/pomi/internal/machine"

// Face names a cat face shown in the menu bar title.
type Face string

// Faces.
const (
	FaceIdle   Face = "idle"
	FaceFocus  Face = "focus"
	FaceBreak  Face = "break"
	FacePaused Face = "paused"
	FaceDone   Face = "done"
	FaceWarn   Face = "warn"
)

// The face texts. They are the only place the ASCII art lives.
const (
	textIdle   = "o_o"
	textFocus  = "0_0"
	textBreak  = "-_-"
	textPaused = "o_0"
	textDone   = "^_^"
	textWarn   = "O_O"
)

// IsValid reports whether f is a known face.
func (f Face) IsValid() bool {
	switch f {
	case FaceIdle, FaceFocus, FaceBreak, FacePaused, FaceDone, FaceWarn:
		return true
	}
	return false
}

// String returns the ASCII text for f, or "" for an unknown face.
func (f Face) String() string {
	switch f {
	case FaceIdle:
		return textIdle
	case FaceFocus:
		return textFocus
	case FaceBreak:
		return textBreak
	case FacePaused:
		return textPaused
	case FaceDone:
		return textDone
	case FaceWarn:
		return textWarn
	}
	return ""
}

// faceFor returns the phase face for state. The warning face is chosen
// separately in titleFor because it depends on the options.
func faceFor(state machine.State) Face {
	switch state.Status {
	case machine.StatusRunning:
		if state.Phase.Kind == machine.PhaseBreak {
			return FaceBreak
		}
		return FaceFocus
	case machine.StatusPaused:
		return FacePaused
	case machine.StatusDone:
		return FaceDone
	}
	return FaceIdle
}
