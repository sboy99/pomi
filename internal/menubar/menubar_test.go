package menubar

import (
	"testing"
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

func TestIconIsValid(t *testing.T) {
	for _, i := range []Icon{IconIdle, IconFocus, IconBreak, IconPaused, IconDone} {
		if !i.IsValid() {
			t.Errorf("%q should be valid", i)
		}
	}
	if Icon("nope").IsValid() || Icon("").IsValid() {
		t.Error("unknown icon should be invalid")
	}
}

func TestIconFor(t *testing.T) {
	focus := running(machine.PhaseFocus, time.Minute)
	brk := running(machine.PhaseBreak, time.Minute)
	tests := []struct {
		name  string
		state machine.State
		want  Icon
	}{
		{"zero state is idle", machine.State{}, IconIdle},
		{"idle", machine.State{Status: machine.StatusIdle}, IconIdle},
		{"running pomo", focus, IconFocus},
		{"running doro", brk, IconBreak},
		{"paused pomo", withStatus(focus, machine.StatusPaused), IconPaused},
		{"paused doro", withStatus(brk, machine.StatusPaused), IconPaused},
		{"done", withStatus(focus, machine.StatusDone), IconDone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := iconFor(tt.state); got != tt.want {
				t.Errorf("iconFor = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTitleFor(t *testing.T) {
	tests := []struct {
		name  string
		state machine.State
		want  string
	}{
		{"idle is empty", machine.State{Status: machine.StatusIdle}, ""},
		{"zero state is empty", machine.State{}, ""},
		{"full pomo", running(machine.PhaseFocus, 25*time.Minute), "25:00"},
		{"no leading zero on minutes", running(machine.PhaseFocus, 5*time.Minute+7*time.Second), "5:07"},
		{"under a minute", running(machine.PhaseBreak, 59*time.Second+time.Second), "1:00"},
		{"max 99 minutes", running(machine.PhaseFocus, 99*time.Minute+59*time.Second), "99:59"},
		{"rounds partial seconds up", running(machine.PhaseFocus, 31*time.Second+time.Millisecond), "0:32"},
		{"bell at exactly warn left", running(machine.PhaseFocus, 30*time.Second), "🔔 0:30"},
		{"no bell at warn+1", running(machine.PhaseFocus, 31*time.Second), "0:31"},
		{"bell on last second", running(machine.PhaseBreak, time.Second), "🔔 0:01"},
		{"paused shows frozen time", withStatus(running(machine.PhaseFocus, 18*time.Minute+42*time.Second), machine.StatusPaused), "18:42 ⏸"},
		{"paused inside bell window has no bell", withStatus(running(machine.PhaseFocus, 10*time.Second), machine.StatusPaused), "0:10 ⏸"},
		{"done", withStatus(running(machine.PhaseFocus, 0), machine.StatusDone), "Done"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := titleFor(tt.state, warn); got != tt.want {
				t.Errorf("titleFor = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTitleForZeroWarnNeverShowsBell(t *testing.T) {
	if got := titleFor(running(machine.PhaseFocus, time.Second), 0); got != "0:01" {
		t.Errorf("titleFor = %q, want 0:01", got)
	}
}
