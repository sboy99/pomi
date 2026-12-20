package main

import (
	"context"

	"github.com/sboy99/pomi/internal/cli"
	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/machine"
)

// chooseStarter runs the session in-process with --foreground and on the
// daemon otherwise.
type chooseStarter struct{ foreground, attached cli.Starter }

func (c chooseStarter) Start(ctx context.Context, settings machine.Settings, opts config.Options) error {
	if opts.Foreground {
		return c.foreground.Start(ctx, settings, opts)
	}
	return c.attached.Start(ctx, settings, opts)
}
