package notify

import (
	"github.com/sboy99/pomi/internal/machine"
)

// warnMessage words the notification for the warn cue.
func warnMessage(s machine.State) (Notification, error) {
	title := formatRemaining(s.Remaining) + " left"
	switch s.Phase.Kind {
	case machine.PhaseFocus:
		return Notification{Title: title, Body: "Pomi’s whiskers are twitching. Break soon."}, nil
	case machine.PhaseBreak:
		return Notification{Title: title, Body: "Pomi is stretching. Focus soon."}, nil
	}
	return Notification{}, unknownPhase(s.Phase.Kind)
}
