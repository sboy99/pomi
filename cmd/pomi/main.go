// Command pomi is a terminal pomodoro timer.
package main

import (
	"fmt"
	"io"
	"os"
)

// version is overridden at build time with
// -ldflags "-X main.version=<value>".
var version = "dev"

func run(out io.Writer) {
	fmt.Fprintf(out, "pomi %s\n", version)
}

func main() {
	run(os.Stdout)
}
