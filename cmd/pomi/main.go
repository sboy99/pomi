// Command pomi is the Pomi command-line entry point.
package main

import (
	"os"

	"github.com/sboy99/pomi/internal/app"
	"github.com/sboy99/pomi/internal/cli"
	"github.com/sboy99/pomi/internal/ipc"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	starter := app.Foreground{In: os.Stdin, Out: os.Stdout}
	os.Exit(cli.Run(cli.NewRoot(version, starter, ipc.NewClient(ipc.SocketPath())), os.Args[1:]))
}
