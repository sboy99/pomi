package menubar

import (
	"strings"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

func pad(s string) string { return s + strings.Repeat(" ", DefaultMinWidth-len(s)) }

func TestTitleFor(t *testing.T) {
	paused := func(d time.Duration) machine.State {
		return withStatus(running(machine.PhaseFocus, d), machine.StatusPaused)
	}
	tests := []struct {
		name  string
		state machine.State
		want  string
	}{
		{"idle", machine.State{Status: machine.StatusIdle}, pad("o_o")},
		{"zero state is idle", machine.State{}, pad("o_o")},
		{"full pomo", running(machine.PhaseFocus, 25*time.Minute), pad("0_0 25:00")},
		{"pomo", running(machine.PhaseFocus, 18*time.Minute+42*time.Second), pad("0_0 18:42")},
		{"doro", running(machine.PhaseBreak, 4*time.Minute+10*time.Second), pad("-_- 4:10")},
		{"no leading zero on minutes", running(machine.PhaseFocus, 5*time.Minute+7*time.Second), pad("0_0 5:07")},
		{"max 99 minutes", running(machine.PhaseBreak, 99*time.Minute+59*time.Second), pad("-_- 99:59")},
		{"rounds partial seconds up", running(machine.PhaseFocus, 31*time.Second+time.Millisecond), pad("0_0 0:32")},
		{"paused shows frozen time", paused(18*time.Minute + 42*time.Second), pad("o_0 18:42")},
		{"paused inside warn window keeps paused face", paused(10 * time.Second), pad("o_0 0:10")},
		{"done is face only", withStatus(running(machine.PhaseFocus, 0), machine.StatusDone), pad("^_^")},
		{"warn at exactly warn left", running(machine.PhaseFocus, 30*time.Second), pad("O_O 0:30")},
		{"no warn at warn+1", running(machine.PhaseFocus, 31*time.Second), pad("0_0 0:31")},
		{"warn on last second", running(machine.PhaseBreak, time.Second), pad("O_O 0:01")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := titleFor(tt.state, DefaultOptions()); got != tt.want {
				t.Errorf("titleFor = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTitleForZeroWarnNeverWarns(t *testing.T) {
	s := running(machine.PhaseFocus, time.Second)
	s.Warn = 0
	if got := titleFor(s, DefaultOptions()); got != pad("0_0 0:01") {
		t.Errorf("titleFor = %q", got)
	}
}

func TestTitleForWidthIsConstantWhileTimeChanges(t *testing.T) {
	for _, secs := range []int{1500, 1499, 600, 599, 61, 60, 59, 10, 1} {
		got := titleFor(running(machine.PhaseFocus, time.Duration(secs)*time.Second), DefaultOptions())
		if len(got) != DefaultMinWidth {
			t.Errorf("%ds: len(%q) = %d, want %d", secs, got, len(got), DefaultMinWidth)
		}
	}
}

func TestTitleForHonoursMinWidth(t *testing.T) {
	opts := DefaultOptions()
	opts.MinWidth = 14
	if got := titleFor(running(machine.PhaseFocus, time.Minute), opts); len(got) != 14 {
		t.Errorf("len(%q) = %d, want 14", got, len(got))
	}
}

func TestTitleForNeverCutsALongTitle(t *testing.T) {
	opts := DefaultOptions()
	opts.MinWidth = 6
	got := titleFor(running(machine.PhaseBreak, 99*time.Minute+59*time.Second), opts)
	if got != "-_- 99:59" {
		t.Errorf("titleFor = %q, want the full title", got)
	}
}

func TestTitleForFaceOnly(t *testing.T) {
	opts := DefaultOptions()
	opts.ShowTime = false
	tests := []struct {
		state machine.State
		want  string
	}{
		{running(machine.PhaseFocus, time.Minute*10), "0_0"},
		{running(machine.PhaseFocus, 5*time.Second), "O_O"},
		{machine.State{}, "o_o"},
	}
	for _, tt := range tests {
		if got := titleFor(tt.state, opts); got != tt.want {
			t.Errorf("titleFor = %q, want %q (no padding without the time)", got, tt.want)
		}
	}
}

func TestTitleForWarnFaceOff(t *testing.T) {
	opts := DefaultOptions()
	opts.WarnFace = false
	if got := titleFor(running(machine.PhaseFocus, 10*time.Second), opts); got != pad("0_0 0:10") {
		t.Errorf("titleFor = %q, want the phase face", got)
	}
}
