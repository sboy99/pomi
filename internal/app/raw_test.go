package app

import (
	"errors"
	"testing"
)

type fakeTerm struct {
	tty      bool
	rawErr   error
	restored int
	restore  error
}

func (f *fakeTerm) terminal() terminal {
	return terminal{
		isTerminal: func() bool { return f.tty },
		makeRaw: func() (func() error, error) {
			if f.rawErr != nil {
				return nil, f.rawErr
			}
			return func() error { f.restored++; return f.restore }, nil
		},
	}
}

func TestWithRawRestoresAfterSuccess(t *testing.T) {
	f := &fakeTerm{tty: true}
	if err := withRaw(f.terminal(), func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if f.restored != 1 {
		t.Fatalf("restored %d times, want 1", f.restored)
	}
}

func TestWithRawRestoresAfterError(t *testing.T) {
	f := &fakeTerm{tty: true}
	boom := errors.New("boom")
	if err := withRaw(f.terminal(), func() error { return boom }); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
	if f.restored != 1 {
		t.Fatalf("restored %d times, want 1", f.restored)
	}
}

func TestWithRawRestoresAfterPanic(t *testing.T) {
	f := &fakeTerm{tty: true}
	func() {
		defer func() { _ = recover() }()
		_ = withRaw(f.terminal(), func() error { panic("bang") })
	}()
	if f.restored != 1 {
		t.Fatalf("restored %d times, want 1", f.restored)
	}
}

func TestWithRawSkipsWhenNotATerminal(t *testing.T) {
	f := &fakeTerm{tty: false, rawErr: errors.New("must not be called")}
	ran := false
	if err := withRaw(f.terminal(), func() error { ran = true; return nil }); err != nil {
		t.Fatal(err)
	}
	if !ran || f.restored != 0 {
		t.Fatalf("ran=%v restored=%d", ran, f.restored)
	}
}

func TestWithRawReturnsRawModeFailureWithoutRunning(t *testing.T) {
	f := &fakeTerm{tty: true, rawErr: errors.New("no raw")}
	ran := false
	if err := withRaw(f.terminal(), func() error { ran = true; return nil }); err == nil || ran {
		t.Fatalf("err=%v ran=%v", err, ran)
	}
}

func TestWithRawReportsRestoreFailure(t *testing.T) {
	f := &fakeTerm{tty: true, restore: errors.New("stuck")}
	if err := withRaw(f.terminal(), func() error { return nil }); err == nil {
		t.Fatal("want restore error")
	}
}
