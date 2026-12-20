//go:build linux

package notify

import (
	"errors"
	"reflect"
	"testing"
)

type linuxFakeRunner struct {
	name string
	args []string
}

func (f *linuxFakeRunner) Run(name string, args ...string) error {
	f.name = name
	f.args = args
	return nil
}

func TestLinuxNotifierRunsNotifySendWithTextAsArguments(t *testing.T) {
	r := &linuxFakeRunner{}
	n := newNotifier(func(string) (string, error) { return "/usr/bin/notify-send", nil }, r)

	err := n.Notify(Notification{Title: "Pomo 1 of 4", Body: "Focus for 25 min."})

	if err != nil {
		t.Fatalf("Notify: %v", err)
	}
	want := []string{"--app-name=Pomi", "Pomo 1 of 4", "Focus for 25 min."}
	if r.name != "notify-send" || !reflect.DeepEqual(r.args, want) {
		t.Fatalf("got %q %q", r.name, r.args)
	}
}

func TestLinuxNotifierIsNoopWhenNotifySendMissing(t *testing.T) {
	r := &linuxFakeRunner{}
	n := newNotifier(func(string) (string, error) { return "", errors.New("not found") }, r)

	err := n.Notify(Notification{Title: "t", Body: "b"})

	if err != nil {
		t.Fatalf("Notify: %v", err)
	}
	if r.name != "" {
		t.Fatalf("runner invoked: %q", r.name)
	}
}
