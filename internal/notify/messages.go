package notify

import (
	"fmt"

	"github.com/sboy99/pomi/internal/machine"
)

// messageFor returns the notification for e, and false when e needs none.
func messageFor(e machine.Event) (Notification, bool) {
	switch {
	case e.Kind == machine.EventPhaseStarted:
		return phaseStartMessage(e.State), true
	case e.Kind == machine.EventCueFired && e.Cue == machine.CueWarn:
		return warnMessage(e.State), true
	case e.Kind == machine.EventSessionEnded:
		return sessionEndMessage(e.State), true
	}
	return Notification{}, false
}

// phaseStartMessage words the notification for a phase beginning.
func phaseStartMessage(s machine.State) Notification {
	length, endsAt := formatLength(s.Phase.Length), formatClock(s.EndsAt)
	if s.Phase.Kind == machine.PhaseBreak {
		return Notification{
			Title: "Doro time · Pomi is napping",
			Body:  fmt.Sprintf("Break for %s. Back at %s.", length, endsAt),
		}
	}
	return Notification{
		Title: focusTitle(s),
		Body:  fmt.Sprintf("Focus for %s. Done at %s.", length, endsAt),
	}
}

// focusTitle words the focus title, omitting the total for open-ended sessions.
func focusTitle(s machine.State) string {
	if s.Lives == 0 {
		return fmt.Sprintf("Pomo %d · Pomi is hunting", s.Life)
	}
	return fmt.Sprintf("Pomo %d of %d · Pomi is hunting", s.Life, s.Lives)
}
