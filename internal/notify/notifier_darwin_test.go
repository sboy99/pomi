//go:build darwin

package notify

import (
	"reflect"
	"testing"
)

type fakeRunner struct {
	name string
	args []string
}

func (f *fakeRunner) Run(name string, args ...string) error {
	f.name = name
	f.args = args
	return nil
}

func TestDarwinNotifierRunsOsascriptWithTextAsArguments(t *testing.T) {
	r := &fakeRunner{}
	n := newNotifier(func(string) (string, error) { return "/usr/bin/osascript", nil }, r)

	err := n.Notify(Notification{Title: "Pomo 1 of 4", Body: "Focus for 25 min."})

	if err != nil {
		t.Fatalf("Notify: %v", err)
	}
	want := []string{
		"-e", "on run argv",
		"-e", "display notification (item 2 of argv) with title (item 1 of argv)",
		"-e", "end run",
		"--", "Pomo 1 of 4", "Focus for 25 min.",
	}
	if r.name != "osascript" || !reflect.DeepEqual(r.args, want) {
		t.Fatalf("got %q %q", r.name, r.args)
	}
}

func TestDarwinNotifierPassesSpecialCharactersUnchanged(t *testing.T) {
	r := &fakeRunner{}
	n := newNotifier(func(string) (string, error) { return "", nil }, r)
	title, body := `a "quoted" \ title`, `it's "x" \ y`

	_ = n.Notify(Notification{Title: title, Body: body})

	tail := r.args[len(r.args)-2:]
	if !reflect.DeepEqual(tail, []string{title, body}) {
		t.Fatalf("got %q", tail)
	}
}
