// Command pomi is the Pomi command-line entry point.
package main

import (
	"os"

	"github.com/sboy99/pomi/internal/cli"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if err := cli.NewRoot(version).Execute(); err != nil {
		os.Exit(1)
	}
}
