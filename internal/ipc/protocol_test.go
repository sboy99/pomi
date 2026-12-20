package ipc_test

import (
	"encoding/json"
	"errors"
	"fmt"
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
		{"ping", ipc.ActionPing, true},
		{"start", ipc.ActionStart, true},
		{"pause", ipc.ActionPause, true},
		{"resume", ipc.ActionResume, true},
		{"skip", ipc.ActionSkip, true},
		{"stop", ipc.ActionStop, true},
		{"status", ipc.ActionStatus, true},
		{"shutdown", ipc.ActionShutdown, true},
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
		{"invalid", ipc.CodeInvalid, true},
		{"version mismatch", ipc.CodeVersionMismatch, true},
		{"old invalid_settings", "invalid_settings", false},
		{"old bad_request", "bad_request", false},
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
	if out.Version != ipc.Version || out.OK || out.Code != ipc.CodeNotPaused || out.Error == "" {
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

func TestErrorResponseJSONIsFlat(t *testing.T) {
	data, err := json.Marshal(ipc.ErrorResponse(machine.ErrNotRunning))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"v":1,"ok":false,"code":"not_running","error":"machine not running"}`
	if string(data) != want {
		t.Fatalf("JSON = %s, want %s", data, want)
	}
}

func TestStartRequestCarriesSettingsAndFlags(t *testing.T) {
	in := ipc.NewStartRequest(machine.DefaultSettings(), true, true)
	data, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var out ipc.Request
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	if out.Action != ipc.ActionStart || out.Settings == nil || !out.Hush || !out.NoNotify {
		t.Fatalf("round trip = %+v", out)
	}
	if *out.Settings != machine.DefaultSettings() {
		t.Fatalf("settings = %+v", *out.Settings)
	}
}

func TestErrorResponseSendsOnlyMessageForIPCError(t *testing.T) {
	resp := ipc.ErrorResponse(&ipc.Error{Code: ipc.CodeVersionMismatch, Message: "protocol version 9, want 1"})

	if resp.Error != "protocol version 9, want 1" {
		t.Fatalf("Error = %q, want bare message", resp.Error)
	}
	if got, want := resp.Err().Error(), "version_mismatch: protocol version 9, want 1"; got != want {
		t.Fatalf("client error = %q, want %q", got, want)
	}
}

func TestWrappedMachineErrorMessageIsNotDoubled(t *testing.T) {
	resp := ipc.ErrorResponse(fmt.Errorf("pause: %w", machine.ErrNotRunning))

	err := resp.Err()

	if !errors.Is(err, machine.ErrNotRunning) {
		t.Fatalf("err = %v, want ErrNotRunning", err)
	}
	if got, want := err.Error(), "pause: "+machine.ErrNotRunning.Error(); got != want {
		t.Fatalf("message = %q, want %q", got, want)
	}
}
