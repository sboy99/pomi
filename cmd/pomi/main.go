// Command pomi is the Pomi command-line entry point.
package main

import (
	"context"
	"fmt"
	"os"
	"runtime"

	"github.com/sboy99/pomi/internal/app"
	"github.com/sboy99/pomi/internal/cli"
	"github.com/sboy99/pomi/internal/daemon"
	"github.com/sboy99/pomi/internal/ipc"
	"github.com/spf13/cobra"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	os.Exit(cli.Run(newRoot(), os.Args[1:]))
}

func newRoot() *cobra.Command {
	client := ipc.NewClient(ipc.SocketPath())
	starter := chooseStarter{
		foreground: app.Foreground{In: os.Stdin, Out: os.Stdout},
		attached:   attachedStarter(client),
	}
	return cli.NewRoot(version, starter, client, runDaemon)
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
func runDaemon(ctx context.Context) error {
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
	return d.Run(ctx, daemon.Options{SocketPath: ipc.SocketPath(), LockPath: ipc.LockPath()})
}
