package daemon_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sboy99/pomi/internal/daemon"
	"github.com/sboy99/pomi/internal/machine"
)

var at = time.Date(2026, 1, 2, 15, 4, 5, 0, time.UTC)

func newLogger(t *testing.T, maxBytes int64) (*daemon.Logger, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pomi.log")
	l, err := daemon.OpenLogger(path, maxBytes)
	if err != nil {
		t.Fatalf("OpenLogger: %v", err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return l, path
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

func TestLogsPhaseStartedLine(t *testing.T) {
	l, path := newLogger(t, daemon.MaxLogBytes)
	l.OnEvent(machine.Event{
		Kind: machine.EventPhaseStarted, At: at,
		State: machine.State{
			Status: machine.StatusRunning, Life: 2, Lives: 4,
			Phase: machine.Phase{Kind: machine.PhaseFocus, Length: 25 * time.Minute, Life: 2},
		},
	})

	want := "2026-01-02T15:04:05Z phase_started phase=focus life=2/4 status=running\n"
	if got := readFile(t, path); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestLogsCueKind(t *testing.T) {
	l, path := newLogger(t, daemon.MaxLogBytes)
	l.OnEvent(machine.Event{
		Kind: machine.EventCueFired, Cue: machine.CueWarn, At: at,
		State: machine.State{Status: machine.StatusRunning, Life: 1, Lives: 0,
			Phase: machine.Phase{Kind: machine.PhaseBreak, Life: 1}},
	})

	want := "2026-01-02T15:04:05Z cue_fired cue=warn phase=break life=1/0 status=running\n"
	if got := readFile(t, path); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestNeverLogsSecondPassed(t *testing.T) {
	l, path := newLogger(t, daemon.MaxLogBytes)
	l.OnEvent(machine.Event{Kind: machine.EventSecondPassed, At: at})
	l.OnEvent(machine.Event{Kind: machine.EventPaused, At: at})

	got := readFile(t, path)
	if strings.Contains(got, "second_passed") {
		t.Fatalf("second_passed was logged: %q", got)
	}
	if strings.Count(got, "\n") != 1 {
		t.Fatalf("want exactly one line, got %q", got)
	}
}

func TestLogfWritesDaemonLine(t *testing.T) {
	l, path := newLogger(t, daemon.MaxLogBytes)
	l.Logf(at, "daemon", "started pid=%d", 42)

	want := "2026-01-02T15:04:05Z daemon started pid=42\n"
	if got := readFile(t, path); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRotatesPastLimitKeepingOneOldFile(t *testing.T) {
	l, path := newLogger(t, 100)
	for i := range 20 {
		l.Logf(at, "daemon", "line-%02d padding padding padding", i)
	}

	old := readFile(t, path+".1")
	cur := readFile(t, path)
	if !strings.Contains(old, "daemon") || !strings.Contains(cur, "line-19") {
		t.Fatalf("unexpected rotation: old=%q cur=%q", old, cur)
	}
	if _, err := os.Stat(path + ".2"); !os.IsNotExist(err) {
		t.Fatalf("pomi.log.2 must not exist, stat err=%v", err)
	}
	if info, _ := os.Stat(path); info.Size() > 100+80 {
		t.Fatalf("current file too large: %d", info.Size())
	}
}

func TestReopeningAppendsAndCountsExistingSize(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pomi.log")
	first, _ := daemon.OpenLogger(path, 60)
	first.Logf(at, "daemon", "one one one one one one")
	_ = first.Close()

	second, err := daemon.OpenLogger(path, 60)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = second.Close() }()
	second.Logf(at, "daemon", "two two two two two two")

	if !strings.Contains(readFile(t, path+".1"), "one") {
		t.Fatalf("existing size not counted; old=%q", readFile(t, path+".1"))
	}
}

func TestOpenLoggerCreatesParentDir(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "state", "pomi.log")
	l, err := daemon.OpenLogger(path, daemon.MaxLogBytes)
	if err != nil {
		t.Fatalf("OpenLogger: %v", err)
	}
	_ = l.Close()
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("log not created: %v", err)
	}
}

func TestDefaultLogPath(t *testing.T) {
	tests := []struct{ goos, want string }{
		{"darwin", "/home/u/Library/Logs/pomi.log"},
		{"linux", "/home/u/.local/state/pomi/pomi.log"},
	}
	for _, tc := range tests {
		if got := daemon.DefaultLogPath(tc.goos, "/home/u"); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.goos, got, tc.want)
		}
	}
}

func TestFailedRotationKeepsLoggingToTheFile(t *testing.T) {
	l, path := newLogger(t, 60)
	if err := os.MkdirAll(path+".1", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path+".1", "keep"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 4; i++ {
		l.Logf(at, "daemon", "line %d", i)
	}

	got := readFile(t, path)
	for _, want := range []string{"line 0", "line 3"} {
		if !strings.Contains(got, want) {
			t.Errorf("log lost %q after failed rotation:\n%s", want, got)
		}
	}
}
