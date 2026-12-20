package cli

// User-facing strings live here so Pomi's voice stays in one place.
const (
	msgRootShort    = "Pomi, the cat who runs your Pomodoro"
	msgStartShort   = "Start a focus session"
	msgVersionShort = "Print the Pomi version"
	msgVersionLine  = "pomi version %s\n"
	msgErrorPrefix  = "Pomi: "

	msgDidYouMean     = "Did you mean pomi %s?"
	msgUnknownCommand = "unknown command %q"

	msgAlsoFormat = " (also %s)"

	flagMoodUsage     = "session mood: kitten (short) or tiger (long)"
	flagPomoUsage     = "focus length, e.g. 25m"
	flagDoroUsage     = "break length, e.g. 5m"
	flagLivesUsage    = "number of rounds; 0 runs until stopped"
	flagWhiskersUsage = "warn this long before a phase ends; 0 turns it off"
	flagNoPawsUsage   = "silence the countdown ticks"
	flagHushUsage     = "silence sound"
	flagNoNotifyUsage = "disable notifications"
)
