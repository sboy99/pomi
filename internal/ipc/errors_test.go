package ipc_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/machine"
)

var mapped = []struct {
	code ipc.Code
	err  error
}{
	{ipc.CodeNotRunning, machine.ErrNotRunning},
	{ipc.CodeAlreadyPaused, machine.ErrAlreadyPaused},
	{ipc.CodeNotPaused, machine.ErrNotPaused},
	{ipc.CodeAlreadyRunning, machine.ErrAlreadyRunning},
	{ipc.CodeInvalid, machine.ErrInvalidSettings},
}

func TestCodeOfMachineErrors(t *testing.T) {
	for _, tt := range mapped {
		t.Run(string(tt.code), func(t *testing.T) {
			if got := ipc.CodeOf(tt.err); got != tt.code {
				t.Fatalf("CodeOf = %q, want %q", got, tt.code)
			}
			wrapped := fmt.Errorf("context: %w", tt.err)
			if got := ipc.CodeOf(wrapped); got != tt.code {
				t.Fatalf("CodeOf(wrapped) = %q, want %q", got, tt.code)
			}
		})
	}
}

func TestErrorFromCodeReturnsMachineError(t *testing.T) {
	for _, tt := range mapped {
		t.Run(string(tt.code), func(t *testing.T) {
			if got := ipc.ErrorFromCode(tt.code, "ignored"); !errors.Is(got, tt.err) {
				t.Fatalf("ErrorFromCode = %v, want %v", got, tt.err)
			}
		})
	}
}

func TestOtherCodesBecomeIPCError(t *testing.T) {
	tests := []struct {
		name string
		code ipc.Code
	}{
		{"version mismatch", ipc.CodeVersionMismatch},
		{"internal", ipc.CodeInternal},
		{"unknown", "from_the_future"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ipc.ErrorFromCode(tt.code, "boom")
			var ie *ipc.Error
			if !errors.As(err, &ie) {
				t.Fatalf("got %T, want *ipc.Error", err)
			}
			if ie.Code != tt.code || ie.Message != "boom" {
				t.Fatalf("got %+v", ie)
			}
			if got := ipc.CodeOf(err); got != tt.code {
				t.Fatalf("CodeOf = %q, want %q", got, tt.code)
			}
		})
	}
}

func TestCodeOfUnmappedErrorIsInternal(t *testing.T) {
	if got := ipc.CodeOf(errors.New("disk on fire")); got != ipc.CodeInternal {
		t.Fatalf("CodeOf = %q, want internal", got)
	}
}
