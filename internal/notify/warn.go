package notify

import (
	"github.com/sboy99/pomi/internal/machine"
)

// warnMessage words the notification for the warn cue.
func warnMessage(s machine.State) Notification {
	body := "Pomi’s whiskers are twitching. Break soon."
	if s.Phase.Kind == machine.PhaseBreak {
		body = "Pomi is stretching. Focus soon."
	}
	return Notification{Title: formatRemaining(s.Remaining) + " left", Body: body}
}
