package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/machine"
	"github.com/sboy99/pomi/internal/view"
)

// Foreground runs a session in the current terminal. It implements cli.Starter.
type Foreground struct {
	In  *os.File
	Out *os.File
}

// Start runs one session with a live view and key handling until it ends.
func (f Foreground) Start(ctx context.Context, settings machine.Settings, opts config.Options) error {
	style := view.DetectStyle(f.Out)
	v := view.NewView(f.Out, style, view.Config{Mood: settings.Preset.Name, Warn: settings.Warn}, time.Now)
	session, err := NewSession(settings, opts, v)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	err = withRaw(fileTerminal(f.In), func() error {
		go func() { _ = view.NewKeys(session.Machine, f.In).Listen(ctx) }()
		return session.Run(ctx)
	})
	if _, werr := fmt.Fprintln(f.Out); werr != nil {
		err = errors.Join(err, werr)
	}
	return err
}
