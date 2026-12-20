package cli

// commandSpec describes one command. Cat words appear only in Cat and in
// user-facing text; code refers to commands by Name.
type commandSpec struct {
	Name    string
	Cat     string
	Aliases []string
	Short   string
}

var commandSpecs = []commandSpec{
	{Name: "start", Cat: "purr", Aliases: []string{"go", "begin"}, Short: "Start a session"},
	{Name: "pause", Cat: "loaf", Aliases: []string{"hold"}, Short: "Pause the running session"},
	{Name: "resume", Cat: "wake", Aliases: []string{"continue", "unpause"}, Short: "Carry on after a pause"},
	{Name: "skip", Cat: "hop", Aliases: []string{"next"}, Short: "Skip to the next phase"},
	{Name: "status", Cat: "peek", Aliases: []string{"time", "left"}, Short: "Show phase and time left"},
	{Name: "stop", Cat: "quit", Aliases: []string{"end", "cancel"}, Short: "End the session"},
}

// allNames returns every name that reaches the command, cat word first.
func (c commandSpec) allNames() []string {
	return append([]string{c.Name, c.Cat}, c.Aliases...)
}
