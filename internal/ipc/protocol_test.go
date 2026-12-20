package ipc_test

import (
	"encoding/json"
	"testing"

	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/machine"
)

func TestActionIsValid(t *testing.T) {
	tests := []struct {
		name string
		in   ipc.Action
		want bool
	}{
		{"pause", ipc.ActionPause, true},
		{"resume", ipc.ActionResume, true},
		{"skip", ipc.ActionSkip, true},
		{"stop", ipc.ActionStop, true},
		{"state", ipc.ActionState, true},
		{"empty", "", false},
		{"unknown", "explode", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.in.IsValid(); got != tt.want {
				t.Fatalf("IsValid(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestCodeIsValid(t *testing.T) {
	tests := []struct {
		name string
		in   ipc.Code
		want bool
	}{
		{"not running", ipc.CodeNotRunning, true},
		{"already paused", ipc.CodeAlreadyPaused, true},
		{"not paused", ipc.CodeNotPaused, true},
		{"already running", ipc.CodeAlreadyRunning, true},
		{"invalid settings", ipc.CodeInvalidSettings, true},
		{"bad request", ipc.CodeBadRequest, true},
		{"internal", ipc.CodeInternal, true},
		{"empty", "", false},
		{"unknown", "nope", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.in.IsValid(); got != tt.want {
				t.Fatalf("IsValid(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestRequestJSONShape(t *testing.T) {
	data, err := json.Marshal(ipc.NewRequest(ipc.ActionPause))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(data), `{"v":1,"action":"pause"}`; got != want {
		t.Fatalf("request JSON = %s, want %s", got, want)
	}
}

func TestResponseJSONRoundTrip(t *testing.T) {
	in := ipc.ErrorResponse(machine.ErrNotPaused)
	data, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var out ipc.Response
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	if out.Version != ipc.Version || out.OK || out.Error == nil || out.Error.Code != ipc.CodeNotPaused {
		t.Fatalf("round trip = %+v", out)
	}
	if err := out.Err(); err != machine.ErrNotPaused {
		t.Fatalf("Err() = %v, want ErrNotPaused", err)
	}
}

func TestOKResponseCarriesState(t *testing.T) {
	st := machine.State{Status: machine.StatusRunning, Life: 2}
	data, err := json.Marshal(ipc.OKResponse(&st))
	if err != nil {
		t.Fatal(err)
	}
	var out ipc.Response
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	if !out.OK || out.Err() != nil || out.State == nil || out.State.Life != 2 || out.State.Status != machine.StatusRunning {
		t.Fatalf("round trip = %+v", out)
	}
}
