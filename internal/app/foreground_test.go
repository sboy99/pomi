package app

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/bus"
	"github.com/sboy99/pomi/internal/clock"
	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/machine"
	"github.com/sboy99/pomi/internal/view"
)

func fakeSessionBuilder(clk clock.Clock) sessionBuilder {
	return func(extra ...bus.Listener[machine.Event]) (*Session, error) {
		return newSession(machine.DefaultSettings(), config.Options{NoNotify: true, Hush: true},
			clk, &fakePlayer{}, &fakeNotifier{}, extra...)
	}
}

type foregroundRun struct {
	out *bytes.Buffer
	err error
}

// runForegroundWith runs the foreground flow, calling act once the session is live.
func runForegroundWith(t *testing.T, tm terminal, in io.Reader, act func(cancel context.CancelFunc)) foregroundRun {
	t.Helper()
	clk := clock.NewFake(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC))
	out := &bytes.Buffer{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- runForeground(ctx, tm, in, out, view.Style{}, machine.DefaultSettings(), fakeSessionBuilder(clk))
	}()
	clk.BlockUntil(2)
	act(cancel)
	select {
	case err := <-done:
		return foregroundRun{out: out, err: err}
	case <-time.After(runTimeout):
		t.Fatal("runForeground did not return")
		return foregroundRun{}
	}
}

func TestForegroundSignalCancelEndsCleanlyWithSingleGoodbyeLine(t *testing.T) {
	pr, pw := io.Pipe()
	defer func() { _ = pw.Close() }()
	run := runForegroundWith(t, (&fakeTerm{}).terminal(), pr, func(cancel context.CancelFunc) { cancel() })
	if run.err != nil {
		t.Fatalf("err = %v, want nil", run.err)
	}
	got := run.out.String()
	if !strings.HasSuffix(got, "pomos done.\n") || strings.HasSuffix(got, "\n\n") {
		t.Fatalf("output should end in exactly one newline after goodbye, got %q", got)
	}
}

func TestForegroundQuitKeyEndsSession(t *testing.T) {
	pr, pw := io.Pipe()
	defer func() { _ = pw.Close() }()
	run := runForegroundWith(t, (&fakeTerm{}).terminal(), pr, func(context.CancelFunc) {
		if _, err := pw.Write([]byte("q")); err != nil {
			t.Errorf("write key: %v", err)
		}
	})
	if run.err != nil {
		t.Fatalf("err = %v, want nil", run.err)
	}
	if !strings.Contains(run.out.String(), "going home") {
		t.Fatalf("no goodbye in %q", run.out.String())
	}
}

func TestForegroundRawTerminalUsesCRLFAndRestores(t *testing.T) {
	ft := &fakeTerm{tty: true}
	pr, pw := io.Pipe()
	defer func() { _ = pw.Close() }()
	run := runForegroundWith(t, ft.terminal(), pr, func(cancel context.CancelFunc) { cancel() })
	if run.err != nil {
		t.Fatalf("err = %v", run.err)
	}
	if ft.restored != 1 {
		t.Fatalf("restored %d times, want 1", ft.restored)
	}
	got := run.out.String()
	if strings.Contains(strings.ReplaceAll(got, "\r\n", ""), "\n") {
		t.Fatalf("bare newline in raw-mode output: %q", got)
	}
}

func TestForegroundPropagatesSessionBuildError(t *testing.T) {
	boom := errors.New("no sounds")
	err := runForeground(context.Background(), (&fakeTerm{}).terminal(), strings.NewReader(""), io.Discard,
		view.Style{}, machine.DefaultSettings(),
		func(...bus.Listener[machine.Event]) (*Session, error) { return nil, boom })
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want %v", err, boom)
	}
}

func TestCRLFWriterTranslatesNewlines(t *testing.T) {
	var buf bytes.Buffer
	n, err := crlfWriter{w: &buf}.Write([]byte("a\nb\n"))
	if err != nil || n != 4 {
		t.Fatalf("Write = %d, %v; want 4, nil", n, err)
	}
	if got := buf.String(); got != "a\r\nb\r\n" {
		t.Fatalf("got %q", got)
	}
}
