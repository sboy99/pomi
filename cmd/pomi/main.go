// Command pomi is the Pomi command-line entry point.
package main

import (
	"context"
	"os"

	"github.com/sboy99/pomi/internal/cli"
	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/machine"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

// stubStarter stands in until the session runner lands.
type stubStarter struct{}

func (stubStarter) Start(context.Context, machine.Settings, config.Options) error { return nil }

func main() {
	os.Exit(cli.Run(cli.NewRoot(version, stubStarter{}), os.Args[1:]))
}
