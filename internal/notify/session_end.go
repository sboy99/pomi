package notify

import (
	"fmt"

	"github.com/sboy99/pomi/internal/machine"
)

// sessionEndMessage words the notification for a session ending.
func sessionEndMessage(s machine.State) Notification {
	if allLivesDone(s) {
		return Notification{
			Title: "Session done",
			Body:  fmt.Sprintf("All %d lives done. Nice hunting!", s.Lives),
		}
	}
	return Notification{Title: "Session stopped", Body: stoppedBody(s)}
}

// allLivesDone reports whether the final life's break ran to completion.
func allLivesDone(s machine.State) bool {
	return s.Lives > 0 && s.Life == s.Lives &&
		s.Phase.Kind == machine.PhaseBreak && s.Remaining == 0
}

// stoppedBody words where an early stop happened, omitting the total for open-ended sessions.
func stoppedBody(s machine.State) string {
	if s.Lives == 0 {
		return fmt.Sprintf("Stopped after %d lives.", s.Life)
	}
	return fmt.Sprintf("Stopped during life %d of %d.", s.Life, s.Lives)
}
