package cli

// User-facing strings live here so Pomi's voice stays in one place.
const (
	msgRootShort    = "Pomi, the cat who runs your Pomodoro"
	msgStartShort   = "Start a focus session"
	msgVersionShort = "Print the Pomi version"
	msgVersionLine  = "pomi version %s\n"
	msgErrorPrefix  = "Pomi: "

	msgPauseShort  = "Pause the running session"
	msgResumeShort = "Resume a paused session"
	msgSkipShort   = "Skip to the next phase"

	msgStatusShort = "Show what Pomi is doing"
	msgStopShort   = "Stop the session"

	msgStatusFocus     = "Pomi is hunting. %s left, pomo %d of %d.\n"
	msgStatusFocusOpen = "Pomi is hunting. %s left, pomo %d.\n"
	msgStatusBreak     = "Pomi is napping. %s left, doro after pomo %d.\n"
	msgStatusPaused    = "Pomi is loafing. %s left.\n"
	msgStatusIdle      = "Pomi is napping. Nothing is running. Start with pomi purr.\n"
	msgGoodbye         = "Pomi going home. %s done.\n"

	msgPaused           = "Pomi is loafing. %s left.\n"
	msgResumedFocus     = "Pomi is hunting again. %s left.\n"
	msgResumedBreak     = "Pomi is napping again. %s left.\n"
	msgSkippedFocus     = "Pomi hopped to pomo %d of %d. %s of focus.\n"
	msgSkippedFocusOpen = "Pomi hopped to pomo %d. %s of focus.\n"
	msgSkippedBreak     = "Pomi hopped to doro. %s of napping.\n"
	msgSkippedEnd       = "Pomi hopped to the end. All done.\n"

	msgNotRunning     = "Pomi isn't running. Start with pomi purr."
	msgAlreadyLoafing = "Pomi is already loafing."
	msgNotLoafing     = "Pomi isn't loafing."

	msgDaemonShort    = "Run or stop the background daemon"
	msgDaemonRunShort = "Run the daemon in the foreground"
	msgDaemonStop     = "Stop the background daemon"
	msgDaemonGone     = "Pomi has left the menu bar.\n"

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
	flagQuietUsage    = "start in the background and return (also --background, -b)"
	flagBackground    = "same as --quiet"
	flagForeground    = "run the session in this process, without the daemon"
)
