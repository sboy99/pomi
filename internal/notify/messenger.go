package notify

import (
	"github.com/sboy99/pomi/internal/config"
	"github.com/sboy99/pomi/internal/machine"
)

// MessengerOptions configures a Messenger.
type MessengerOptions struct {
	// Switch, if set, is checked before each notification; off shows none
	// until it is turned on again. Nil means always on.
	Switch config.Switch
	// OnError, if set, receives notifier failures. They are never fatal.
	OnError func(error)
}

// Messenger is a bus listener that shows a notification for events that need one.
type Messenger struct {
	notifier Notifier
	onError  func(error)
	sw       config.Switch
}

// NewMessenger returns a Messenger that shows notifications through notifier.
func NewMessenger(notifier Notifier, opts MessengerOptions) *Messenger {
	return &Messenger{notifier: notifier, onError: opts.OnError, sw: opts.Switch}
}

// OnEvent shows the notification for e, if any. It never plays sound.
func (m *Messenger) OnEvent(e machine.Event) {
	if !config.IsOn(m.sw) {
		return
	}
	n, ok, err := messageFor(e)
	if err == nil && ok {
		err = m.notifier.Notify(n)
	}
	if err != nil && m.onError != nil {
		m.onError(err)
	}
}
