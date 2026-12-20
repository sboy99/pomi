package session

import (
	"reflect"
	"testing"
	"time"
)

func secs(n int) time.Duration { return time.Duration(n) * time.Second }

func cuesAt(kind CueKind, offsets ...int) []Cue {
	out := make([]Cue, 0, len(offsets))
	for _, o := range offsets {
		out = append(out, Cue{Kind: kind, Offset: secs(o)})
	}
	return out
}

func join(groups ...[]Cue) []Cue {
	var out []Cue
	for _, g := range groups {
		out = append(out, g...)
	}
	return out
}

func focusStart() []Cue { return cuesAt(CueStart, 0) }
func ticks(n int) []Cue {
	offs := make([]int, n)
	for i := range offs {
		offs[i] = i + 1
	}
	return cuesAt(CuePawTick, offs...)
}

func TestSchedule(t *testing.T) {
	tests := []struct {
		name  string
		phase Phase
		lead  time.Duration
		want  []Cue
	}{
		{
			name:  "25 minute focus with 30s lead",
			phase: Phase{Kind: PhaseFocus, Length: 25 * time.Minute},
			lead:  secs(30),
			want:  join(focusStart(), ticks(10), cuesAt(CueWarning, 1470), cuesAt(CueCountdown, 1496)),
		},
		{
			name:  "5 minute break with 30s lead",
			phase: Phase{Kind: PhaseBreak, Length: 5 * time.Minute},
			lead:  secs(30),
			want:  join(cuesAt(CueWarning, 270), cuesAt(CueCountdown, 296)),
		},
		{
			name:  "50 minute focus with 30s lead",
			phase: Phase{Kind: PhaseFocus, Length: 50 * time.Minute},
			lead:  secs(30),
			want:  join(focusStart(), ticks(10), cuesAt(CueWarning, 2970), cuesAt(CueCountdown, 2996)),
		},
		{
			name:  "10 minute break with 30s lead",
			phase: Phase{Kind: PhaseBreak, Length: 10 * time.Minute},
			lead:  secs(30),
			want:  join(cuesAt(CueWarning, 570), cuesAt(CueCountdown, 596)),
		},
		{
			name:  "20s break with 30s lead has no warning but keeps countdown",
			phase: Phase{Kind: PhaseBreak, Length: secs(20)},
			lead:  secs(30),
			want:  cuesAt(CueCountdown, 16),
		},
		{
			name:  "lead equal to length skips warning",
			phase: Phase{Kind: PhaseBreak, Length: secs(30)},
			lead:  secs(30),
			want:  cuesAt(CueCountdown, 26),
		},
		{
			name:  "lead 0 removes warning",
			phase: Phase{Kind: PhaseBreak, Length: 5 * time.Minute},
			lead:  0,
			want:  cuesAt(CueCountdown, 296),
		},
		{
			name:  "lead of 4s yields warning before countdown at same offset",
			phase: Phase{Kind: PhaseBreak, Length: 5 * time.Minute},
			lead:  secs(4),
			want:  join(cuesAt(CueWarning, 296), cuesAt(CueCountdown, 296)),
		},
		{
			name:  "focus shorter than 10s keeps only paw ticks that fit",
			phase: Phase{Kind: PhaseFocus, Length: secs(6)},
			lead:  secs(30),
			want:  join(focusStart(), ticks(2), cuesAt(CueCountdown, 2), cuesAt(CuePawTick, 3, 4, 5)),
		},
		{
			name:  "countdown skipped for phases of 4s or less",
			phase: Phase{Kind: PhaseFocus, Length: secs(4)},
			lead:  secs(30),
			want:  join(focusStart(), ticks(3)),
		},
		{
			name:  "1s break has no cues",
			phase: Phase{Kind: PhaseBreak, Length: secs(1)},
			lead:  secs(30),
			want:  nil,
		},
		{
			name:  "warning colliding with a paw tick sorts after the tick",
			phase: Phase{Kind: PhaseFocus, Length: secs(40)},
			lead:  secs(30),
			want:  join(focusStart(), ticks(10), cuesAt(CueWarning, 10), cuesAt(CueCountdown, 36)),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Schedule(tt.phase, tt.lead)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Schedule() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCueKindString(t *testing.T) {
	tests := map[CueKind]string{
		CueStart: "start", CuePawTick: "paw-tick", CueWarning: "warning", CueCountdown: "countdown",
	}
	for k, want := range tests {
		if got := k.String(); got != want {
			t.Errorf("%d.String() = %q, want %q", k, got, want)
		}
	}
}
