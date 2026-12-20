package notify

import (
	"fmt"

	"github.com/sboy99/pomi/internal/machine"
)

// messageFor returns the notification for e. The bool is false when e needs
// none; the error is non-nil when e should notify but its phase has no wording.
func messageFor(e machine.Event) (Notification, bool, error) {
	switch {
	case e.Kind == machine.EventPhaseStarted:
		return withMessage(phaseStartMessage(e.State))
	case e.Kind == machine.EventCueFired && e.Cue == machine.CueWarn:
		return withMessage(warnMessage(e.State))
	case e.Kind == machine.EventSessionEnded:
		return sessionEndMessage(e.State), true, nil
	}
	return Notification{}, false, nil
}

// withMessage adapts a (Notification, error) result to messageFor's shape.
func withMessage(n Notification, err error) (Notification, bool, error) {
	if err != nil {
		return Notification{}, false, err
	}
	return n, true, nil
}

// phaseStartMessage words the notification for a phase beginning.
func phaseStartMessage(s machine.State) (Notification, error) {
	length, endsAt := formatLength(s.Phase.Length), formatClock(s.EndsAt)
	switch s.Phase.Kind {
	case machine.PhaseBreak:
		return Notification{
			Title: "Doro time · Pomi is napping",
			Body:  fmt.Sprintf("Break for %s. Back at %s.", length, endsAt),
		}, nil
	case machine.PhaseFocus:
		return Notification{
			Title: focusTitle(s),
			Body:  fmt.Sprintf("Focus for %s. Done at %s.", length, endsAt),
		}, nil
	}
	return Notification{}, unknownPhase(s.Phase.Kind)
}

// focusTitle words the focus title, omitting the total for open-ended sessions.
func focusTitle(s machine.State) string {
	if s.Lives == 0 {
		return fmt.Sprintf("Pomo %d · Pomi is hunting", s.Life)
	}
	return fmt.Sprintf("Pomo %d of %d · Pomi is hunting", s.Life, s.Lives)
}
