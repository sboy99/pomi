package cli

import (
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sboy99/pomi/internal/config"
	"github.com/spf13/cobra"
)

const (
	defaultMood     = string(config.MoodKitten)
	defaultLives    = 4
	defaultWhiskers = 30 * time.Second
)

func newStartCmd(starter Starter) *cobra.Command {
	var flags config.Flags
	cmd := &cobra.Command{
		Use:     "start",
		Aliases: []string{"purr", "go", "begin"},
		Short:   msgStartShort,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			settings, opts, err := config.Build(flags)
			if err != nil {
				return err
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return starter.Start(ctx, settings, opts)
		},
	}
	f := cmd.Flags()
	f.SetNormalizeFunc(normalizeAliases)
	f.StringVarP(&flags.Mood, "mood", "m", defaultMood, flagMoodUsage)
	f.StringVar(&flags.Pomo, "pomo", "", withAliases(flagPomoUsage, "pomo"))
	f.StringVar(&flags.Doro, "doro", "", withAliases(flagDoroUsage, "doro"))
	f.IntVarP(&flags.Lives, "lives", "l", defaultLives, withAliases(flagLivesUsage, "lives"))
	f.DurationVar(&flags.Whiskers, "whiskers", defaultWhiskers, withAliases(flagWhiskersUsage, "whiskers"))
	f.BoolVar(&flags.NoPaws, "no-paws", false, withAliases(flagNoPawsUsage, "no-paws"))
	f.BoolVar(&flags.Hush, "hush", false, withAliases(flagHushUsage, "hush"))
	f.BoolVar(&flags.NoNotify, "no-notify", false, flagNoNotifyUsage)
	f.BoolVarP(&flags.Quiet, "quiet", "q", false, flagQuietUsage)
	// -b needs a flag of its own: pflag has no shorthand-only flags.
	f.BoolVarP(&flags.Quiet, "background", "b", false, flagBackgroundUsage)
	f.BoolVar(&flags.Foreground, "foreground", false, flagForegroundUsage)
	_ = f.MarkHidden("background")
	_ = f.MarkHidden("foreground")
	return cmd
}
