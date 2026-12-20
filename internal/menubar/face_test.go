package menubar

import (
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

func TestFaceIsValid(t *testing.T) {
	for _, f := range []Face{FaceIdle, FaceFocus, FaceBreak, FacePaused, FaceDone, FaceWarn} {
		if !f.IsValid() {
			t.Errorf("%q should be valid", f)
		}
	}
	if Face("nope").IsValid() || Face("").IsValid() {
		t.Error("unknown face should be invalid")
	}
}

func TestFaceString(t *testing.T) {
	want := map[Face]string{
		FaceIdle: "o_o", FaceFocus: "0_0", FaceBreak: "-_-",
		FacePaused: "o_0", FaceDone: "^_^", FaceWarn: "O_O",
	}
	for f, text := range want {
		if got := f.String(); got != text {
			t.Errorf("%q.String() = %q, want %q", string(f), got, text)
		}
	}
}

func TestFaceStringIsASCII(t *testing.T) {
	for _, f := range []Face{FaceIdle, FaceFocus, FaceBreak, FacePaused, FaceDone, FaceWarn} {
		for _, b := range []byte(f.String()) {
			if b >= 128 {
				t.Errorf("%q has non-ASCII byte %#x", string(f), b)
			}
		}
	}
}

func TestFaceFor(t *testing.T) {
	focus := running(machine.PhaseFocus, time.Minute+time.Second*31)
	brk := running(machine.PhaseBreak, 5*time.Minute)
	tests := []struct {
		name  string
		state machine.State
		want  Face
	}{
		{"zero state is idle", machine.State{}, FaceIdle},
		{"idle", machine.State{Status: machine.StatusIdle}, FaceIdle},
		{"running pomo", focus, FaceFocus},
		{"running doro", brk, FaceBreak},
		{"paused pomo", withStatus(focus, machine.StatusPaused), FacePaused},
		{"paused doro", withStatus(brk, machine.StatusPaused), FacePaused},
		{"done", withStatus(focus, machine.StatusDone), FaceDone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := faceFor(tt.state); got != tt.want {
				t.Errorf("faceFor = %q, want %q", string(got), string(tt.want))
			}
		})
	}
}
