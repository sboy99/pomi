package daemon

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/sboy99/pomi/internal/machine"
)

// MaxLogBytes is the size past which the log is rotated.
const MaxLogBytes int64 = 1 << 20

const (
	logDirMode  = 0o755
	logFileMode = 0o644
	timeLayout  = time.RFC3339
)

// DefaultLogPath returns the log file path for goos under home.
func DefaultLogPath(goos, home string) string {
	if goos == "darwin" {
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
		return
	}
	if l.size > 0 && l.size+int64(len(line)) > l.maxBytes {
		if err := l.rotate(); err != nil {
			fmt.Fprintf(os.Stderr, "pomi: rotate log: %v\n", err)
			return
		}
	}
	n, err := l.file.WriteString(line)
	l.size += int64(n)
	if err != nil {
		fmt.Fprintf(os.Stderr, "pomi: write log: %v\n", err)
	}
}

func (l *Logger) rotate() error {
	if err := l.file.Close(); err != nil {
		return fmt.Errorf("close log: %w", err)
	}
	l.file = nil
	if err := os.Rename(l.path, l.path+".1"); err != nil {
		return fmt.Errorf("rename log: %w", err)
	}
	return l.open()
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
