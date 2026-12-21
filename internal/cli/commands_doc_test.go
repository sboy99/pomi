package cli_test

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/sboy99/pomi/internal/cli"
	"github.com/spf13/pflag"
)

var alsoFlags = regexp.MustCompile(`--[a-z-]+|-[a-z]\b`)

func TestCommandsDocListsEveryCommandAliasAndFlag(t *testing.T) {
	// Arrange
	raw, err := os.ReadFile("../../docs/commands.md")
	if err != nil {
		t.Fatalf("read docs/commands.md: %v", err)
	}
	doc := string(raw)
	root := cli.NewRoot("pomi dev", &fakeStarter{}, &fakeRemote{}, &fakeWatcher{}, noDaemon)

	// Act
	var missing []string
	need := func(token string) {
		if !strings.Contains(doc, "`"+token+"`") {
			missing = append(missing, token)
		}
	}
	for _, token := range []string{"help", "completion"} {
		need(token)
	}
	root.Flags().VisitAll(func(f *pflag.Flag) { needFlag(f, need) })
	for _, cmd := range root.Commands() {
		need(cmd.Name())
		for _, alias := range cmd.Aliases {
			need(alias)
		}
		cmd.Flags().VisitAll(func(f *pflag.Flag) { needFlag(f, need) })
	}

	// Assert
	if len(missing) > 0 {
		t.Errorf("docs/commands.md is missing: %v", missing)
	}
}

func needFlag(f *pflag.Flag, need func(string)) {
	if f.Name == "help" {
		return
	}
	need("--" + f.Name)
	if f.Shorthand != "" {
		need("-" + f.Shorthand)
	}
	if _, rest, ok := strings.Cut(f.Usage, "(also "); ok {
		for _, alias := range alsoFlags.FindAllString(rest, -1) {
			need(alias)
		}
	}
}
