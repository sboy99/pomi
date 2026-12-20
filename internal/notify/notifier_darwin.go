//go:build darwin

package notify

// osascriptLines is the AppleScript body; the text arrives as argv items so it
// is never concatenated into script source.
var osascriptLines = []string{
	"on run argv",
	"display notification (item 2 of argv) with title (item 1 of argv)",
	"end run",
}

// darwinNotifier shows notifications through osascript, without a sound.
type darwinNotifier struct{ r runner }

// Notify runs osascript with title and body as separate arguments.
func (d darwinNotifier) Notify(n Notification) error {
	return d.r.Run("osascript", osascriptArgs(n)...)
}

// osascriptArgs builds the osascript argument list for n.
func osascriptArgs(n Notification) []string {
	args := make([]string, 0, 2*len(osascriptLines)+3)
	for _, line := range osascriptLines {
		args = append(args, "-e", line)
	}
	return append(args, "--", n.Title, n.Body)
}

// platformNotifier returns the osascript notifier, or a no-op when osascript
// is not on PATH.
func platformNotifier(lookPath lookPathFunc, r runner) Notifier {
	if _, err := lookPath("osascript"); err != nil {
		return noopNotifier{}
	}
	return darwinNotifier{r: r}
}
