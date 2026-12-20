package daemon

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/sboy99/pomi/internal/clock"
	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/menubar"
)

// IdleTimeout is how long the daemon waits with no session before exiting.
const IdleTimeout = 30 * time.Minute

const (
	lockFileMode = 0o600
	runDirMode   = 0o700
)

// Options configures Run.
type Options struct {
	SocketPath string
	LockPath   string
	// Clock drives the idle timeout; nil means the real clock.
	Clock clock.Clock
	// MenuBar, if non-nil, builds the menu bar the daemon shows. It gets the
	// daemon as its Controller. Run hands the calling goroutine to it, so on
	// macOS call Run from the main goroutine.
	MenuBar func(menubar.Controller) MenuBar
}

// Run creates the lock and socket directories, holds the single-instance lock, then serves until shutdown, idle
// timeout or ctx cancellation. It returns nil at once when another daemon
// already holds the lock.
func (d *Daemon) Run(ctx context.Context, opts Options) error {
	if opts.Clock == nil {
		opts.Clock = clock.NewReal()
	}
	for _, path := range []string{opts.LockPath, opts.SocketPath} {
		if err := os.MkdirAll(filepath.Dir(path), runDirMode); err != nil {
			return fmt.Errorf("create run dir: %w", err)
		}
	}
	release, held, err := acquireLock(opts.LockPath)
	if err != nil {
		return err
	}
	if held {
		return nil
	}
	defer release()
	if opts.MenuBar != nil {
		return d.serveWithMenu(ctx, opts)
	}
	return d.serve(ctx, opts)
}

// serve listens and serves until an exit condition, logging start and stop.
func (d *Daemon) serve(ctx context.Context, opts Options) error {
	ln, err := ipc.Listen(opts.SocketPath)
	if err != nil {
		d.logf("error: listen on %s: %v", opts.SocketPath, err)
		return err
	}
	d.logf("daemon started pid=%d socket=%s", os.Getpid(), opts.SocketPath)

	serveCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	served := make(chan error, 1)
	go func() {
		served <- ipc.Serve(serveCtx, ln, d)
		cancel()
	}()

	reason := d.waitForExit(ctx, serveCtx, opts.Clock)
	d.stopSession()
	cancel()
	serveErr := <-served
	if serveErr != nil {
		d.logf("error: serve: %v", serveErr)
	}
	d.logf("daemon stopped: %s", reason)
	return serveErr
}

// waitForExit blocks until shutdown, idle timeout, ctx cancel or server end,
// and says which.
func (d *Daemon) waitForExit(ctx, serveCtx context.Context, clk clock.Clock) string {
	idle := make(chan struct{})
	watchCtx, stop := context.WithCancel(serveCtx)
	defer stop()
	go d.watchIdle(watchCtx, clk, idle)
	select {
	case <-d.shutdown:
		return "shutdown requested"
	case <-idle:
		return "idle timeout"
	case <-serveCtx.Done():
		if ctx.Err() != nil {
			return "context cancelled"
		}
		return "server ended"
	}
}

// watchIdle closes idle once no session has run for IdleTimeout.
func (d *Daemon) watchIdle(ctx context.Context, clk clock.Clock, idle chan<- struct{}) {
	for {
		if d.active() != nil {
			select {
			case <-d.activity:
				continue
			case <-ctx.Done():
				return
			}
		}
		select {
		case <-clk.After(IdleTimeout):
			if d.active() == nil && !d.hasMenuBar() {
				close(idle)
				return
			}
		case <-d.activity:
		case <-ctx.Done():
			return
		}
	}
}

// acquireLock takes a non-blocking exclusive flock on path. held is true when
// another process already owns it.
func acquireLock(path string) (release func(), held bool, err error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, lockFileMode)
	if err != nil {
		return nil, false, fmt.Errorf("open lock: %w", err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, true, nil
		}
		return nil, false, fmt.Errorf("lock %s: %w", path, err)
	}
	return func() { _ = f.Close() }, false, nil
}
