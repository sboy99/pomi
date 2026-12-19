package cli

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/sboy99/pomi/internal/config"
)

func startCommand(spec commandSpec) *cobra.Command {
	cmd := &cobra.Command{
		Use:     spec.Name,
		Aliases: append([]string{spec.Cat}, spec.Aliases...),
		Short:   spec.Short,
		Args:    cobra.NoArgs,
		RunE:    runStart,
	}
	registerStringFlags(cmd.Flags(), startFlags)
	return cmd
}

func runStart(cmd *cobra.Command, _ []string) error {
	settings, err := config.Resolve(rawFromFlags(cmd))
	if err != nil {
		return describeFieldError(err)
	}
	writePlan(cmd.OutOrStdout(), settings)
	return nil
}

func rawFromFlags(cmd *cobra.Command) config.Raw {
	flags := cmd.Flags()
	get := func(name string) string {
		value, _ := flags.GetString(name)
		return value
	}
	return config.Raw{
		Mood:   get(flagFor(startFlags, config.FieldMood)),
		Focus:  get(flagFor(startFlags, config.FieldFocus)),
		Break:  get(flagFor(startFlags, config.FieldBreak)),
		Rounds: get(flagFor(startFlags, config.FieldRounds)),
	}
}

// describeFieldError prefixes a validation error with the flag it came from.
func describeFieldError(err error) error {
	var fieldErr *config.FieldError
	if !errors.As(err, &fieldErr) {
		return err
	}
	return fmt.Errorf("--%s: %s", flagFor(startFlags, fieldErr.Field), fieldErr.Msg)
}

// writePlan prints the resolved settings. It is a temporary stand-in until
// start runs a real session.
func writePlan(out io.Writer, settings config.Settings) {
	fmt.Fprintln(out, "Pomi plan (temporary: no timer started)")
	fmt.Fprintf(out, "mood: %s\n", moodName(settings.Preset))
	fmt.Fprintf(out, "focus: %s\n", formatDuration(settings.FocusDuration))
	fmt.Fprintf(out, "break: %s\n", formatDuration(settings.BreakDuration))
	fmt.Fprintf(out, "rounds: %s\n", formatRounds(settings.Rounds))
}

func moodName(preset config.Preset) string {
	if preset == config.PresetLong {
		return "tiger"
	}
	return "kitten"
}

func formatRounds(rounds int) string {
	if rounds == 0 {
		return "until stopped"
	}
	return strconv.Itoa(rounds)
}

// formatDuration drops zero units, so 40m0s prints as 40m.
func formatDuration(d time.Duration) string {
	text := d.String()
	if strings.HasSuffix(text, "m0s") {
		text = strings.TrimSuffix(text, "0s")
	}
	if strings.HasSuffix(text, "h0m") {
		text = strings.TrimSuffix(text, "0m")
	}
	return text
}
