package machine

import (
	"testing"
	"time"
)

const sec = time.Second

func ticks(n int) []Cue {
	out := make([]Cue, n)
	for i := range out {
		out[i] = Cue{Kind: CueTick, Offset: time.Duration(i) * sec}
	}
	return out
}

func join(parts ...[]Cue) []Cue {
	var out []Cue
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func one(k CueKind, off time.Duration) []Cue { return []Cue{{Kind: k, Offset: off}} }

func assertCues(t *testing.T, got, want []Cue) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d\ngot  %v\nwant %v", len(got), len(want), got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("cue %d = %v, want %v", i, got[i], want[i])
		}
	}
}

type cueCase struct {
	name  string
	phase Phase
	s     Settings
	want  []Cue
}

func runCueCases(t *testing.T, tests []cueCase) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertCues(t, cuesFor(tc.phase, tc.s), tc.want)
		})
	}
}

func TestCuesFor(t *testing.T) {
	def := DefaultSettings()
	long := def
	long.Preset = PresetLong

	tests := []cueCase{
		{"kitten focus", Phase{PhaseFocus, 25 * time.Minute, 1}, def, join(
			one(CueStart, 0), ticks(10),
			one(CueWarn, 24*time.Minute+30*sec),
			one(CueCountdown, 24*time.Minute+56*sec),
			one(CueEnd, 25*time.Minute))},
		{"kitten break", Phase{PhaseBreak, 5 * time.Minute, 1}, def, join(
			one(CueWarn, 4*time.Minute+30*sec),
			one(CueCountdown, 4*time.Minute+56*sec),
			one(CueEnd, 5*time.Minute))},
		{"tiger focus", Phase{PhaseFocus, 50 * time.Minute, 1}, long, join(
			one(CueStart, 0), ticks(10),
			one(CueWarn, 49*time.Minute+30*sec),
			one(CueCountdown, 49*time.Minute+56*sec),
			one(CueEnd, 50*time.Minute))},
		{"tiger break", Phase{PhaseBreak, 10 * time.Minute, 1}, long, join(
			one(CueWarn, 9*time.Minute+30*sec),
			one(CueCountdown, 9*time.Minute+56*sec),
			one(CueEnd, 10*time.Minute))},
	}
	runCueCases(t, tests)
}

func TestCuesForEdgeCases(t *testing.T) {
	tests := []cueCase{
		{"ticks zero", Phase{PhaseFocus, 25 * time.Minute, 1}, Settings{Preset: PresetShort, Lives: 4, Warn: 30 * sec}, join(
			one(CueStart, 0),
			one(CueWarn, 24*time.Minute+30*sec),
			one(CueCountdown, 24*time.Minute+56*sec),
			one(CueEnd, 25*time.Minute))},
		{"warn zero", Phase{PhaseBreak, 5 * time.Minute, 1}, Settings{Preset: PresetShort, Lives: 4, Ticks: 10 * sec}, join(
			one(CueCountdown, 4*time.Minute+56*sec),
			one(CueEnd, 5*time.Minute))},
		{"3 second phase drops negative cues", Phase{PhaseBreak, 3 * sec, 1}, Settings{Warn: 2 * sec}, join(
			one(CueWarn, 1*sec),
			one(CueEnd, 3*sec))},
		{"equal offsets ordered start tick warn countdown end", Phase{PhaseFocus, 4 * sec, 1}, Settings{Warn: 4 * sec, Ticks: 1 * sec}, join(
			one(CueStart, 0), one(CueTick, 0), one(CueWarn, 0), one(CueCountdown, 0),
			one(CueEnd, 4*sec))},
	}
	runCueCases(t, tests)
}

func TestCuesForWarnAndCountdownTie(t *testing.T) {
	got := cuesFor(Phase{PhaseBreak, time.Minute, 1}, Settings{Warn: 4 * sec})
	assertCues(t, got, join(one(CueWarn, time.Minute-4*sec), one(CueCountdown, time.Minute-4*sec), one(CueEnd, time.Minute)))
}

func TestCueKindIsValid(t *testing.T) {
	for _, k := range []CueKind{CueStart, CueTick, CueWarn, CueCountdown, CueEnd} {
		if !k.IsValid() {
			t.Errorf("cue %q reported invalid", k)
		}
	}
	if CueKind("").IsValid() {
		t.Error("unknown cue kind reported valid")
	}
}

func TestCueKindValuesAreSpelledAsSpecified(t *testing.T) {
	got := []CueKind{CueStart, CueTick, CueWarn, CueCountdown, CueEnd}
	want := []string{"start", "tick", "warn", "countdown", "end"}
	for i := range want {
		if string(got[i]) != want[i] {
			t.Errorf("value %d = %q, want %q", i, got[i], want[i])
		}
	}
}
