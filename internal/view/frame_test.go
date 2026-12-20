package view

import (
	"strings"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

var (
	fixedNow = time.Date(2026, 1, 2, 22, 45, 0, 0, time.UTC)
	endsAt   = time.Date(2026, 1, 2, 23, 4, 0, 0, time.UTC)
)

func runningState(kind machine.PhaseKind, life, lives int) machine.State {
	return machine.State{
		Status:    machine.StatusRunning,
		Phase:     machine.Phase{Kind: kind, Life: life},
		Life:      life,
		Lives:     lives,
		Remaining: 18*time.Minute + 42*time.Second,
		EndsAt:    endsAt,
	}
}

var kittenCfg = Config{Mood: "kitten", Warn: 30 * time.Second}

type frameCase struct {
	name  string
	state machine.State
	cfg   Config
	style Style
	want  []string
}

var frameCases = []frameCase{
	{
		name:  "focus with unicode and colour off",
		state: runningState(machine.PhaseFocus, 2, 4),
		cfg:   kittenCfg,
		style: Style{Unicode: true},
		want: []string{
			`   /\_/\     POMO · hunting          life ●●○○ · kitten`,
			`  ( o.o )    18:42 left              done at 11:04 PM`,
			`   > ^ <     space loaf · s skip · q quit`,
		},
	},
	{
		name:  "break with unicode and colour off",
		state: runningState(machine.PhaseBreak, 2, 4),
		cfg:   kittenCfg,
		style: Style{Unicode: true},
		want: []string{
			`   /\_/\     DORO · napping ᶻ ᶻ      life ●●○○ · kitten`,
			`  ( -.- )    18:42 left              back at 11:04 PM`,
			`   > ^ <     space loaf · s skip · q quit`,
		},
	},
	{
		name:  "focus ascii",
		state: runningState(machine.PhaseFocus, 2, 4),
		cfg:   kittenCfg,
		style: Style{},
		want: []string{
			`   /\_/\     POMO - hunting          life 2/4 - kitten`,
			`  ( o.o )    18:42 left              done at 11:04 PM`,
			`   > ^ <     space loaf - s skip - q quit`,
		},
	},
	{
		name:  "break ascii has no zzz",
		state: runningState(machine.PhaseBreak, 1, 4),
		cfg:   kittenCfg,
		style: Style{},
		want: []string{
			`   /\_/\     DORO - napping          life 1/4 - kitten`,
			`  ( -.- )    18:42 left              back at 11:04 PM`,
			`   > ^ <     space loaf - s skip - q quit`,
		},
	},
	{
		name:  "unlimited lives shows life number",
		state: runningState(machine.PhaseFocus, 3, 0),
		cfg:   kittenCfg,
		style: Style{Unicode: true},
		want: []string{
			`   /\_/\     POMO · hunting          life 3 · kitten`,
			`  ( o.o )    18:42 left              done at 11:04 PM`,
			`   > ^ <     space loaf · s skip · q quit`,
		},
	},
	{
		name:  "no mood omits the suffix",
		state: runningState(machine.PhaseFocus, 1, 2),
		cfg:   Config{},
		style: Style{Unicode: true},
		want: []string{
			`   /\_/\     POMO · hunting          life ●○`,
			`  ( o.o )    18:42 left              done at 11:04 PM`,
			`   > ^ <     space loaf · s skip · q quit`,
		},
	},
	{
		name:  "focus with colour paints the time pink",
		state: runningState(machine.PhaseFocus, 2, 4),
		cfg:   kittenCfg,
		style: Style{Color: true, Unicode: true},
		want: []string{
			`   /\_/\     POMO · hunting          life ●●○○ · kitten`,
			"  ( o.o )    \x1b[38;5;211m18:42 left\x1b[0m              done at 11:04 PM",
			`   > ^ <     space loaf · s skip · q quit`,
		},
	},
	{
		name:  "break with colour paints the time cyan",
		state: runningState(machine.PhaseBreak, 2, 4),
		cfg:   kittenCfg,
		style: Style{Color: true, Unicode: true},
		want: []string{
			`   /\_/\     DORO · napping ᶻ ᶻ      life ●●○○ · kitten`,
			"  ( -.- )    \x1b[38;5;80m18:42 left\x1b[0m              back at 11:04 PM",
			`   > ^ <     space loaf · s skip · q quit`,
		},
	},
}

func TestFrame(t *testing.T) {
	for _, tt := range frameCases {
		t.Run(tt.name, func(t *testing.T) {
			got := frame(tt.state, tt.cfg, tt.style, fixedNow)
			if strings.Join(got, "\n") != strings.Join(tt.want, "\n") {
				t.Errorf("frame mismatch\n got:\n%s\nwant:\n%s",
					strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
			}
		})
	}
}

func TestFrameDerivesEndFromNowWhenEndsAtIsZero(t *testing.T) {
	state := runningState(machine.PhaseFocus, 1, 0)
	state.EndsAt = time.Time{}
	state.Remaining = 19 * time.Minute

	got := frame(state, Config{}, Style{}, fixedNow)

	if !strings.HasSuffix(got[1], "done at 11:04 PM") {
		t.Errorf("line 2 = %q, want done at 11:04 PM", got[1])
	}
}

func TestFrameShowsHoursForLongPhases(t *testing.T) {
	state := runningState(machine.PhaseFocus, 1, 0)
	state.Remaining = time.Hour + 2*time.Minute + 3*time.Second

	got := frame(state, Config{}, Style{}, fixedNow)

	if !strings.Contains(got[1], "1:02:03 left") {
		t.Errorf("line 2 = %q, want 1:02:03 left", got[1])
	}
}

func TestFrameRoundsPartialSecondsUp(t *testing.T) {
	state := runningState(machine.PhaseFocus, 1, 0)
	state.Remaining = 59*time.Second + 400*time.Millisecond

	got := frame(state, Config{}, Style{}, fixedNow)

	if !strings.Contains(got[1], "01:00 left") {
		t.Errorf("line 2 = %q, want 01:00 left", got[1])
	}
}

func pausedState() machine.State {
	state := runningState(machine.PhaseFocus, 2, 4)
	state.Status = machine.StatusPaused
	state.EndsAt = time.Time{}
	state.PausedAt = fixedNow.Add(-2 * time.Minute)
	return state
}

func warningState(remaining time.Duration) machine.State {
	state := runningState(machine.PhaseFocus, 2, 4)
	state.Remaining = remaining
	return state
}

var stateCases = []frameCase{
	{
		name:  "paused unicode",
		state: pausedState(),
		cfg:   kittenCfg,
		style: Style{Unicode: true},
		want: []string{
			`   /\_/\     LOAFING · paused        life ●●○○ · kitten`,
			`  ( ^.^ )    18:42 left, frozen      paused 2 min`,
			`   > ^ <     space wake · s skip · q quit`,
		},
	},
	{
		name:  "paused ascii",
		state: pausedState(),
		cfg:   kittenCfg,
		style: Style{},
		want: []string{
			`   /\_/\     LOAFING - paused        life 2/4 - kitten`,
			`  ( ^.^ )    18:42 left, frozen      paused 2 min`,
			`   > ^ <     space wake - s skip - q quit`,
		},
	},
	{
		name:  "paused colour paints the time grey",
		state: pausedState(),
		cfg:   kittenCfg,
		style: Style{Color: true, Unicode: true},
		want: []string{
			`   /\_/\     LOAFING · paused        life ●●○○ · kitten`,
			"  ( ^.^ )    \x1b[38;5;245m18:42 left, frozen\x1b[0m      paused 2 min",
			`   > ^ <     space wake · s skip · q quit`,
		},
	},
	{
		name:  "paused for under a minute shows 0 min",
		state: func() machine.State { s := pausedState(); s.PausedAt = fixedNow.Add(-20 * time.Second); return s }(),
		cfg:   kittenCfg,
		style: Style{Unicode: true},
		want: []string{
			`   /\_/\     LOAFING · paused        life ●●○○ · kitten`,
			`  ( ^.^ )    18:42 left, frozen      paused 0 min`,
			`   > ^ <     space wake · s skip · q quit`,
		},
	},
	{
		name:  "warning unicode",
		state: warningState(30 * time.Second),
		cfg:   kittenCfg,
		style: Style{Unicode: true},
		want: []string{
			`   /\_/\     POMO · hunting          life ●●○○ · kitten`,
			`  ( O.O )    00:30 left 🔔 30s       done at 11:04 PM`,
			`   > ^ <     space loaf · s skip · q quit`,
		},
	},
	{
		name:  "warning ascii has no bell",
		state: warningState(30 * time.Second),
		cfg:   kittenCfg,
		style: Style{},
		want: []string{
			`   /\_/\     POMO - hunting          life 2/4 - kitten`,
			`  ( O.O )    00:30 left 30s          done at 11:04 PM`,
			`   > ^ <     space loaf - s skip - q quit`,
		},
	},
	{
		name:  "warning colour paints the time yellow",
		state: warningState(12 * time.Second),
		cfg:   kittenCfg,
		style: Style{Color: true, Unicode: true},
		want: []string{
			`   /\_/\     POMO · hunting          life ●●○○ · kitten`,
			"  ( O.O )    \x1b[38;5;220m00:12 left 🔔 12s\x1b[0m       done at 11:04 PM",
			`   > ^ <     space loaf · s skip · q quit`,
		},
	},
	{
		name:  "just outside the warn window stays normal",
		state: warningState(31 * time.Second),
		cfg:   kittenCfg,
		style: Style{Unicode: true},
		want: []string{
			`   /\_/\     POMO · hunting          life ●●○○ · kitten`,
			`  ( o.o )    00:31 left              done at 11:04 PM`,
			`   > ^ <     space loaf · s skip · q quit`,
		},
	},
	{
		name:  "zero warn never warns",
		state: warningState(5 * time.Second),
		cfg:   Config{Mood: "kitten"},
		style: Style{Unicode: true},
		want: []string{
			`   /\_/\     POMO · hunting          life ●●○○ · kitten`,
			`  ( o.o )    00:05 left              done at 11:04 PM`,
			`   > ^ <     space loaf · s skip · q quit`,
		},
	},
}

func TestFrameStates(t *testing.T) {
	for _, tt := range stateCases {
		t.Run(tt.name, func(t *testing.T) {
			got := frame(tt.state, tt.cfg, tt.style, fixedNow)
			if strings.Join(got, "\n") != strings.Join(tt.want, "\n") {
				t.Errorf("frame mismatch\n got:\n%s\nwant:\n%s",
					strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
			}
		})
	}
}

func TestFinishedSessionFrameShowsNoWarning(t *testing.T) {
	for _, status := range []machine.Status{machine.StatusDone, machine.StatusIdle} {
		t.Run(string(status), func(t *testing.T) {
			state := runningState(machine.PhaseBreak, 2, 4)
			state.Status = status
			state.Remaining = 0

			got := strings.Join(frame(state, kittenCfg, Style{Unicode: true}, fixedNow), "\n")

			if strings.Contains(got, "O.O") || strings.Contains(got, bell) {
				t.Fatalf("finished frame shows warning:\n%s", got)
			}
		})
	}
}

func TestPausedMinutesAreNeverHuge(t *testing.T) {
	tests := []struct {
		name     string
		pausedAt time.Time
	}{
		{"zero PausedAt", time.Time{}},
		{"future PausedAt", fixedNow.Add(time.Hour)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := pausedState()
			state.PausedAt = tt.pausedAt

			got := frame(state, kittenCfg, Style{Unicode: true}, fixedNow)

			if !strings.HasSuffix(got[1], "paused 0 min") {
				t.Fatalf("line 2 = %q, want suffix %q", got[1], "paused 0 min")
			}
		})
	}
}
