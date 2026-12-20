package menubar

import (
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

const warn = 30 * time.Second

func running(kind machine.PhaseKind, remaining time.Duration) machine.State {
	return machine.State{
		Status:    machine.StatusRunning,
		Phase:     machine.Phase{Kind: kind, Length: 25 * time.Minute, Life: 1},
		Remaining: remaining,
		Warn:      warn,
	}
}

func withStatus(s machine.State, status machine.Status) machine.State {
	s.Status = status
	return s
}
