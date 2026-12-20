package cli

// User-facing strings live here so Pomi's voice stays in one place.
const (
	msgRootShort    = "Pomi, the cat who runs your Pomodoro"
	msgStartShort   = "Start a focus session"
	msgVersionShort = "Print the Pomi version"
	msgVersionLine  = "pomi version {{.Version}}\n"
	msgErrorPrefix  = "Pomi: "

	msgDidYouMean     = "Did you mean pomi %s?"
	msgUnknownCommand = "unknown command %q"

	flagMoodUsage     = "session mood: kitten (short) or tiger (long)"
	flagPomoUsage     = "focus length, e.g. 25m (also --focus, --work)"
	flagDoroUsage     = "break length, e.g. 5m (also --break, --rest)"
	flagLivesUsage    = "number of rounds; 0 runs until stopped (also --rounds)"
	flagWhiskersUsage = "warn this long before a phase ends; 0 turns it off (also --warn)"
	flagNoPawsUsage   = "silence the countdown ticks (also --no-ticks)"
	flagHushUsage     = "silence sound (also --mute, --silent)"
	flagNoNotifyUsage = "disable notifications"
)
