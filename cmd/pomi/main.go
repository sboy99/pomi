// Command pomi is a terminal pomodoro timer.
package main

import (
	"os"

	"github.com/sboy99/pomi/internal/cli"
)

// version is overridden at build time with
// -ldflags "-X main.version=<value>".
var version = "dev"

func main() {
	os.Exit(cli.Execute(os.Args[1:], os.Stdout, os.Stderr, version))
}
