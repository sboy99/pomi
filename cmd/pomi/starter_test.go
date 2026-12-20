package main

import (
	"context"
	"testing"

	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/machine"
)

type recordingStarter struct{ calls int }

func (r *recordingStarter) Start(context.Context, machine.Settings, config.Options) error {
	r.calls++
	return nil
}

func TestChooseStarterPicksForegroundOnlyWhenAsked(t *testing.T) {
	cases := []struct {
		name           string
		opts           config.Options
		wantForeground int
		wantAttached   int
	}{
		{"default is attached", config.Options{}, 0, 1},
		{"quiet is attached", config.Options{Quiet: true}, 0, 1},
		{"foreground flag", config.Options{Foreground: true}, 1, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fg, at := &recordingStarter{}, &recordingStarter{}

			err := chooseStarter{foreground: fg, attached: at}.Start(context.Background(), machine.Settings{}, c.opts)

			if err != nil || fg.calls != c.wantForeground || at.calls != c.wantAttached {
				t.Errorf("err=%v foreground=%d attached=%d", err, fg.calls, at.calls)
			}
		})
	}
}
