package menubar

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/sboy99/pomi/internal/machine"
)

// fixedWidth is the min width the padding tests ask for.
const fixedWidth = 5

// fixedOptions pads the time to fixedWidth.
func fixedOptions() Options {
	opts := DefaultOptions()
	opts.MinWidth = fixedWidth
	return opts
}

// pad left-pads s with non-breaking spaces to fixedWidth.
func pad(s string) string { return strings.Repeat(padChar, max(0, fixedWidth-len(s))) + s }

func TestTitleForDefaultsToTheBareTime(t *testing.T) {
	for want, d := range map[string]time.Duration{
		"0:43":  43 * time.Second,
		"9:59":  9*time.Minute + 59*time.Second,
		"10:00": 10 * time.Minute,
	} {
		if got := titleFor(running(machine.PhaseFocus, d), DefaultOptions()); got != want {
			t.Errorf("titleFor = %q, want %q (no padding by default)", got, want)
		}
	}
}

func TestTitleFor(t *testing.T) {
	paused := func(d time.Duration) machine.State {
		return withStatus(running(machine.PhaseFocus, d), machine.StatusPaused)
	}
	tests := []struct {
		name  string
		state machine.State
		want  string
	}{
		{"idle has no text", machine.State{Status: machine.StatusIdle}, ""},
		{"zero state has no text", machine.State{}, ""},
		{"full pomo", running(machine.PhaseFocus, 25*time.Minute), pad("25:00")},
		{"doro", running(machine.PhaseBreak, 4*time.Minute+10*time.Second), pad("4:10")},
		{"no leading zero on minutes", running(machine.PhaseFocus, 5*time.Minute+7*time.Second), pad("5:07")},
		{"max 99 minutes", running(machine.PhaseBreak, 99*time.Minute+59*time.Second), "99:59"},
		{"rounds partial seconds up", running(machine.PhaseFocus, 31*time.Second+time.Millisecond), pad("0:32")},
		{"paused shows frozen time", paused(18*time.Minute + 42*time.Second), pad("18:42")},
		{"done has no text", withStatus(running(machine.PhaseFocus, 0), machine.StatusDone), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := titleFor(tt.state, fixedOptions()); got != tt.want {
				t.Errorf("titleFor = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTitleForWidthIsConstantWhileTimeChanges(t *testing.T) {
	for _, secs := range []int{1500, 1499, 600, 599, 61, 60, 59, 10, 1} {
		got := titleFor(running(machine.PhaseFocus, time.Duration(secs)*time.Second), fixedOptions())
		if n := utf8.RuneCountInString(got); n != fixedWidth {
			t.Errorf("%ds: %q has %d characters, want %d", secs, got, n, fixedWidth)
		}
	}
}

func TestTitleForPadsOnTheLeftWithNonBreakingSpaces(t *testing.T) {
	got := titleFor(running(machine.PhaseFocus, time.Minute), fixedOptions())
	if !strings.HasPrefix(got, padChar) || strings.Contains(got, " ") || !strings.HasSuffix(got, "1:00") {
		t.Errorf("titleFor = %q, want NBSP padding on the left and no plain spaces", got)
	}
}

func TestTitleForHonoursMinWidth(t *testing.T) {
	opts := DefaultOptions()
	opts.MinWidth = 9
	got := titleFor(running(machine.PhaseFocus, time.Minute), opts)
	if n := utf8.RuneCountInString(got); n != 9 {
		t.Errorf("%q has %d characters, want 9", got, n)
	}
}

func TestTitleForNeverCutsALongTime(t *testing.T) {
	opts := DefaultOptions()
	opts.MinWidth = 4
	if got := titleFor(running(machine.PhaseBreak, 99*time.Minute+59*time.Second), opts); got != "99:59" {
		t.Errorf("titleFor = %q, want the full time", got)
	}
}

func TestTitleForIconOnly(t *testing.T) {
	opts := DefaultOptions()
	opts.ShowTime = false
	if got := titleFor(running(machine.PhaseFocus, time.Minute*10), opts); got != "" {
		t.Errorf("titleFor = %q, want empty with show_time off", got)
	}
}
