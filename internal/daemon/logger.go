package daemon

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/sboy99/pomi/internal/clock"
	"github.com/sboy99/pomi/internal/machine"
)

// MaxLogBytes is the size past which the log is rotated.
const MaxLogBytes int64 = 1 << 20

const (
	logDirMode  = 0o755
	goosDarwin  = "darwin"
	logFileMode = 0o644
	timeLayout  = time.RFC3339
)

// DefaultLogPath returns the log file path for goos under home.
func DefaultLogPath(goos, home string) string {
	if goos == goosDarwin {
		return filepath.Join(home, "Library", "Logs", "pomi.log")
	}
	return filepath.Join(home, ".local", "state", "pomi", "pomi.log")
}

// Logger writes one line per machine event, plus daemon lines, to a log file.
// When the file would grow past its limit it is renamed to <path>.1, replacing
// any older rotation. It is safe for concurrent use.
type Logger struct {
	mu       sync.Mutex
	path     string
	maxBytes int64
	file     *os.File
	size     int64
}

// OpenLogger opens (creating if needed) the log at path, rotating past maxBytes.
func OpenLogger(path string, maxBytes int64) (*Logger, error) {
	if err := os.MkdirAll(filepath.Dir(path), logDirMode); err != nil {
		return nil, fmt.Errorf("create log dir: %w", err)
	}
	l := &Logger{path: path, maxBytes: maxBytes}
	if err := l.open(); err != nil {
		return nil, err
	}
	return l, nil
}

func (l *Logger) open() error {
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, logFileMode)
	if err != nil {
		return fmt.Errorf("open log: %w", err)
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return fmt.Errorf("stat log: %w", err)
	}
	l.file, l.size = f, info.Size()
	return nil
}

// clockLog writes diagnostic lines under the name "daemon", stamped by clk.
type clockLog struct {
	l   *Logger
	clk clock.Clock
}

func (c clockLog) Logf(format string, args ...any) { c.l.Logf(c.clk.Now(), "daemon", format, args...) }

// Diagnostics returns an EventLogger writing daemon lines to l, timed by clk
// (the real clock when nil).
func (l *Logger) Diagnostics(clk clock.Clock) EventLogger {
	if clk == nil {
		clk = clock.NewReal()
	}
	return clockLog{l: l, clk: clk}
}

// OnEvent logs e, except the per-second event. It implements bus.Listener.
func (l *Logger) OnEvent(e machine.Event) {
	if e.Kind == machine.EventSecondPassed {
		return
	}
	s := e.State
	fields := fmt.Sprintf("phase=%s life=%d/%d status=%s", s.Phase.Kind, s.Life, s.Lives, s.Status)
	if e.Kind == machine.EventCueFired {
		fields = "cue=" + string(e.Cue) + " " + fields
	}
	l.Logf(e.At, string(e.Kind), "%s", fields)
}

// Logf writes "<time> <name> <message>" as one line.
func (l *Logger) Logf(at time.Time, name, format string, args ...any) {
	line := fmt.Sprintf("%s %s %s\n", at.UTC().Format(timeLayout), name, fmt.Sprintf(format, args...))
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		if err := l.open(); err != nil {
			fmt.Fprintf(os.Stderr, "pomi: reopen log: %v\n", err)
			return
		}
	}
	if l.size > 0 && l.size+int64(len(line)) > l.maxBytes {
		if err := l.rotate(); err != nil {
			fmt.Fprintf(os.Stderr, "pomi: rotate log: %v\n", err)
		}
	}
	if l.file == nil {
		return
	}
	n, err := l.file.WriteString(line)
	l.size += int64(n)
	if err != nil {
		fmt.Fprintf(os.Stderr, "pomi: write log: %v\n", err)
	}
}

// rotate moves the log aside and starts a fresh file. If the rename fails the
// current file stays open and keeps receiving lines. If only the reopen fails,
// file is nil and the next write tries to open it again.
func (l *Logger) rotate() error {
	if err := os.Rename(l.path, l.path+".1"); err != nil {
		return fmt.Errorf("rename log: %w", err)
	}
	old := l.file
	l.file = nil
	closeErr := old.Close()
	if err := l.open(); err != nil {
		return err
	}
	if closeErr != nil {
		return fmt.Errorf("close log: %w", closeErr)
	}
	return nil
}

// Close closes the log file. Later writes are dropped.
func (l *Logger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return nil
	}
	err := l.file.Close()
	l.file = nil
	return err
}
