package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/sboy99/pomi/internal/cli"
)

func TestNewRootPrintsVersion(t *testing.T) {
	root := cli.NewRoot("dev")
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"--version"})

	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if got, want := out.String(), "pomi version dev\n"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestNewRootWithoutArgsPrintsHelp(t *testing.T) {
	root := cli.NewRoot("dev")
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{})

	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if !strings.Contains(out.String(), "Pomi, the cat who runs your Pomodoro") {
		t.Errorf("help output missing description: %q", out.String())
	}
}
