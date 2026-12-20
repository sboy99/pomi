//go:build linux

package notify

// linuxNotifier shows notifications through notify-send.
type linuxNotifier struct{ r runner }

// Notify runs notify-send with title and body as separate arguments.
func (l linuxNotifier) Notify(n Notification) error {
	return l.r.Run("notify-send", "--app-name=Pomi", n.Title, n.Body)
}

// platformNotifier returns the notify-send notifier, or a no-op when
// notify-send is not on PATH.
func platformNotifier(lookPath lookPathFunc, r runner) Notifier {
	if _, err := lookPath("notify-send"); err != nil {
		return noopNotifier{}
	}
	return linuxNotifier{r: r}
}
