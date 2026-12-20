package menubar

import "github.com/sboy99/pomi/internal/machine"

// Icon names a menu bar icon.
type Icon string

// Icons.
const (
	IconIdle   Icon = "idle"
	IconFocus  Icon = "focus"
	IconBreak  Icon = "break"
	IconPaused Icon = "paused"
	IconDone   Icon = "done"
)

// IsValid reports whether i is a known icon.
func (i Icon) IsValid() bool {
	switch i {
	case IconIdle, IconFocus, IconBreak, IconPaused, IconDone:
		return true
	}
	return false
}

// iconFor returns the icon that shows state.
func iconFor(state machine.State) Icon {
	switch state.Status {
	case machine.StatusRunning:
		if state.Phase.Kind == machine.PhaseBreak {
			return IconBreak
		}
		return IconFocus
	case machine.StatusPaused:
		return IconPaused
	case machine.StatusDone:
		return IconDone
	}
	return IconIdle
}
