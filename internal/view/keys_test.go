package view

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

// fakeController records calls and reports a configurable status.
type fakeController struct {
	mu     sync.Mutex
	calls  []string
	status machine.Status
	err    error
	// stateErr, when set, makes State fail.
	stateErr error
}

func (f *fakeController) record(name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, name)
	return f.err
}

func (f *fakeController) Pause() error {
	err := f.record("pause")
	if err == nil {
		f.setStatus(machine.StatusPaused)
	}
	return err
}

func (f *fakeController) Resume() error {
	err := f.record("resume")
	if err == nil {
		f.setStatus(machine.StatusRunning)
	}
	return err
}

func (f *fakeController) Skip() error { return f.record("skip") }

func (f *fakeController) Stop() (machine.State, error) {
	return machine.State{}, f.record("stop")
}

func (f *fakeController) State() (machine.State, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.stateErr != nil {
		return machine.State{}, f.stateErr
	}
	return machine.State{Status: f.status}, nil
}

func (f *fakeController) setStatus(s machine.Status) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.status = s
}

func (f *fakeController) got() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

func equal(a, b []string) bool { return strings.Join(a, ",") == strings.Join(b, ",") }

func TestKeysMapKeysToControllerCalls(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"space toggles, s skips, q stops", " " + " " + "s" + "q", []string{"pause", "resume", "skip", "stop"}},
		{"ctrl+c stops", "\x03", []string{"stop"}},
		{"unknown keys are ignored", "xyz\n", nil},
		{"input after stop is not read", "q ", []string{"stop"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeController{status: machine.StatusRunning}

			err := NewKeys(fake, strings.NewReader(tt.input)).Listen(context.Background())

			if err != nil {
				t.Fatalf("Listen: %v", err)
			}
			if got := fake.got(); !equal(got, tt.want) {
				t.Errorf("calls = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestKeysSpaceResumesWhenPaused(t *testing.T) {
	fake := &fakeController{status: machine.StatusPaused}

	_ = NewKeys(fake, strings.NewReader(" ")).Listen(context.Background())

	if got := fake.got(); !equal(got, []string{"resume"}) {
		t.Errorf("calls = %v, want [resume]", got)
	}
}

func TestKeysControllerErrorsDoNotEndListen(t *testing.T) {
	fake := &fakeController{status: machine.StatusRunning, err: errors.New("boom")}

	err := NewKeys(fake, strings.NewReader("sss")).Listen(context.Background())

	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	if got := fake.got(); len(got) != 3 {
		t.Errorf("calls = %v, want 3 skips", got)
	}
}

func TestKeysFailingStateInSpaceToggleDoesNotEndListen(t *testing.T) {
	fake := &fakeController{status: machine.StatusRunning, stateErr: errors.New("not running")}

	err := NewKeys(fake, strings.NewReader(" s")).Listen(context.Background())

	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	if got := fake.got(); !equal(got, []string{"skip"}) {
		t.Errorf("calls = %v, want [skip] (no pause or resume on failed State)", got)
	}
}

func TestKeysContextCancelEndsListen(t *testing.T) {
	pr, pw := io.Pipe()
	t.Cleanup(func() { _ = pw.Close() })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- NewKeys(&fakeController{}, pr).Listen(ctx) }()

	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Listen = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Listen did not return after cancel")
	}
}
