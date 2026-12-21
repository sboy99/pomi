// Command pomi is the Pomi command-line entry point.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"strings"

	"github.com/sboy99/pomi/internal/app"
	"github.com/sboy99/pomi/internal/cli"
	"github.com/sboy99/pomi/internal/clock"
	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/daemon"
	"github.com/sboy99/pomi/internal/ipc"
	"github.com/sboy99/pomi/internal/menubar"
	"github.com/spf13/cobra"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

// init pins the main goroutine to the main OS thread: the macOS menu bar
// (Cocoa) must run its event loop there, and the daemon gives it that goroutine.
func init() { runtime.LockOSThread() }

func main() {
	os.Exit(cli.Run(newRoot(), os.Args[1:]))
}

func newRoot() *cobra.Command {
	client := ipc.NewClient(ipc.SocketPath())
	attached := attachedStarter(client)
	starter := chooseStarter{
		foreground: app.Foreground{In: os.Stdin, Out: os.Stdout},
		attached:   attached,
	}
	return cli.NewRoot(version, starter, client, attached, runDaemon)
}

// attachedStarter spawns `<this binary> daemon run` on demand.
func attachedStarter(client *ipc.Client) *app.Attached {
	exe, err := os.Executable()
	if err != nil {
		exe = os.Args[0]
	}
	spawner := daemon.NewSpawner(client.Ping, exe)
	return app.NewAttached(spawner, client, os.Stdout).WithTerminal(os.Stdin, os.Stdout)
}

// runDaemon serves the daemon until shutdown, idle timeout or ctx is cancelled.
func runDaemon(ctx context.Context, noMenuBar bool) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find home dir: %w", err)
	}
	logger, err := daemon.OpenLogger(daemon.DefaultLogPath(runtime.GOOS, home), daemon.MaxLogBytes)
	if err != nil {
		return err
	}
	defer func() { _ = logger.Close() }()
	d := daemon.New(daemon.NewAppFactory(), logger, logger.Diagnostics(nil))
	settings, err := config.LoadMenuBar(config.MenuBarPath(home, os.Getenv), os.Getenv)
	if err != nil {
		return err
	}
	opts := daemon.Options{SocketPath: ipc.SocketPath(), LockPath: ipc.LockPath()}
	if !noMenuBar && settings.Enabled && menubar.Available() {
		opts.MenuBar = newMenuBar(logger.Diagnostics(nil), settings)
	}
	return d.Run(ctx, opts)
}

// newMenuBar returns the menu bar factory for the daemon: the real menu bar,
// shaped by the [menubar] settings and warning as each session's settings say.
func newMenuBar(log daemon.EventLogger, settings config.MenuBar) func(menubar.Controller) daemon.MenuBar {
	opts := menubar.Options{MinWidth: settings.MinWidth, ShowTime: settings.ShowTime, WarnFace: settings.WarnFace}
	return func(c menubar.Controller) daemon.MenuBar {
		return menubar.New(c, clock.NewReal(), slog.New(slog.NewTextHandler(logWriter{log}, nil)), opts)
	}
}

// logWriter sends slog output to the daemon log.
type logWriter struct{ log daemon.EventLogger }

func (w logWriter) Write(p []byte) (int, error) {
	w.log.Logf("%s", strings.TrimRight(string(p), "\n"))
	return len(p), nil
}
