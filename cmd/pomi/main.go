// Command pomi is a terminal pomodoro timer.
package main

import (
	"fmt"
	"os"

	"github.com/sboy99/pomi/internal/cli"
)

// version is overridden at build time with
// -ldflags "-X main.version=<value>".
var version = "dev"

func main() {
	if err := cli.Execute(os.Args[1:], os.Stdout, os.Stderr, version); err != nil {
		fmt.Fprintf(os.Stderr, "pomi: %v\n", err)
		os.Exit(1)
	}
}
