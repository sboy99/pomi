package cli

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/sboy99/pomi/internal/config"
)

func startCommand(spec commandSpec, args []string) *cobra.Command {
	cmd := &cobra.Command{
		Use:     spec.Name,
		Aliases: append([]string{spec.Cat}, spec.Aliases...),
		Short:   spec.Short,
		Args:    cobra.NoArgs,
		RunE:    func(cmd *cobra.Command, _ []string) error { return runStart(cmd, args) },
	}
	registerFlags(cmd.Flags(), startFlags)
	return cmd
}

// runStart receives the typed arguments because pflag normalises aliases away,
// and alias-plus-canonical conflicts can only be seen in the raw spellings.
func runStart(cmd *cobra.Command, args []string) error {
	if err := checkAliasConflict(startFlags, args); err != nil {
		return err
	}
	raw, err := rawFromFlags(cmd)
	if err != nil {
		return err
	}
	settings, err := config.Resolve(raw)
	if err != nil {
		return describeFieldError(err)
	}
	return writePlan(cmd.OutOrStdout(), settings)
}

// flagReader reads flag values and remembers the first read error.
type flagReader struct {
	flags *pflag.FlagSet
	err   error
}

func (r *flagReader) text(name string) string {
	value, err := r.flags.GetString(name)
	r.err = errors.Join(r.err, err)
	return value
}

func (r *flagReader) on(name string) bool {
	value, err := r.flags.GetBool(name)
	r.err = errors.Join(r.err, err)
	return value
}

func rawFromFlags(cmd *cobra.Command) (config.Raw, error) {
	reader := &flagReader{flags: cmd.Flags()}
	get, on := reader.text, reader.on
	raw := config.Raw{
		Preset: get(flagFor(startFlags, config.FieldPreset)),
		Focus:  get(flagFor(startFlags, config.FieldFocus)),
		Break:  get(flagFor(startFlags, config.FieldBreak)),
		Rounds: get(flagFor(startFlags, config.FieldRounds)),

		WarningLead: get(flagFor(startFlags, config.FieldWarningLead)),
		NoTicks:     on(flagNoTicks),
		Mute:        on(flagMute),
		NoNotify:    on(flagNoNotify),
		Quiet:       on(flagQuiet),
	}
	return raw, reader.err
}

// describeFieldError prefixes a validation error with the flag it came from.
func describeFieldError(err error) error {
	var fieldErr *config.FieldError
	if !errors.As(err, &fieldErr) {
		return err
	}
	return fmt.Errorf("--%s: %w", flagFor(startFlags, fieldErr.Field), fieldErr)
}

// writePlan prints the resolved settings. It is a temporary stand-in until
// start runs a real session.
func writePlan(out io.Writer, settings config.Settings) error {
	lines := []string{
		"Pomi plan (temporary: no timer started)",
		"mood: " + presetName(settings.Preset),
		"focus: " + formatDuration(settings.FocusDuration),
		"break: " + formatDuration(settings.BreakDuration),
		"rounds: " + formatRounds(settings.Rounds),
		"warning lead: " + formatWarningLead(settings.WarningLead),
		"sounds: " + onOff(settings.Sounds),
		"paw ticks: " + onOff(settings.PawTicks),
		"notifications: " + onOff(settings.Notifications),
		"quiet: " + onOff(settings.Quiet),
	}
	_, err := io.WriteString(out, strings.Join(lines, "\n")+"\n")
	return err
}

func formatWarningLead(lead time.Duration) string {
	if lead == 0 {
		return "disabled"
	}
	return formatDuration(lead)
}

func onOff(enabled bool) string {
	if enabled {
		return "on"
	}
	return "off"
}

func presetName(preset config.Preset) string {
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
