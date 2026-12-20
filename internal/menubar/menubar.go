package menubar

import (
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/sboy99/pomi/internal/bus"
	"github.com/sboy99/pomi/internal/clock"
	"github.com/sboy99/pomi/internal/machine"
)

// doneDuration is how long Done stays on screen before the idle look returns.
const doneDuration = 5 * time.Second

// MenuBar mirrors session events into the menu bar and sends menu clicks to
// the Controller.
type MenuBar struct {
	tray       tray
	controller Controller
	warn       time.Duration
	clock      clock.Clock
	logger     *slog.Logger

	closeOnce sync.Once
	quit      chan struct{}

	mu      sync.Mutex
	ready   bool
	gen     int // bumped on each event; stale done-reverts are ignored
	state   machine.State
	icon    Icon
	title   string
	menu    menuModel
	written bool // icon, title and menu hold what the tray shows
}

var _ bus.Listener[machine.Event] = (*MenuBar)(nil)

// New returns a MenuBar for the platform tray. warn is the length of the bell
// window at the end of a phase.
func New(c Controller, warn time.Duration, clk clock.Clock, logger *slog.Logger) *MenuBar {
	return newMenuBar(newTray(), c, warn, clk, logger)
}

func newMenuBar(t tray, c Controller, warn time.Duration, clk clock.Clock, logger *slog.Logger) *MenuBar {
	return &MenuBar{
		tray:       t,
		controller: c,
		warn:       warn,
		clock:      clk,
		logger:     logger,
		quit:       make(chan struct{}),
	}
}

// Run shows the menu bar item and blocks until Quit or Close. It returns an
// error if the tray cannot start.
func (m *MenuBar) Run() error {
	return m.tray.Run(m.onReady, m.onClick)
}

// Close removes the menu bar item and makes Run return. It is safe to call
// more than once.
func (m *MenuBar) Close() {
	m.closeOnce.Do(func() {
		close(m.quit)
		m.tray.Quit()
	})
}

// OnEvent shows the session state carried by e.
func (m *MenuBar) OnEvent(e machine.Event) {
	m.mu.Lock()
	m.gen++
	m.state = e.State
	m.render()
	gen := m.gen
	m.mu.Unlock()
	if e.State.Status == machine.StatusDone {
		go m.revertAfterDone(gen)
	}
}

func (m *MenuBar) onReady() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ready = true
	m.render()
}

// revertAfterDone shows idle once doneDuration passes, unless a newer event
// arrived or the menu bar closed first.
func (m *MenuBar) revertAfterDone(gen int) {
	select {
	case <-m.clock.After(doneDuration):
	case <-m.quit:
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.gen != gen {
		return
	}
	m.state = machine.State{}
	m.render()
}

// render writes to the tray only the values that changed. Caller holds mu.
func (m *MenuBar) render() {
	if !m.ready {
		return
	}
	icon, title, menu := iconFor(m.state), titleFor(m.state, m.warn), newMenuModel(m.state)
	if !m.written || icon != m.icon {
		m.tray.SetIcon(icon)
	}
	if !m.written || title != m.title {
		m.tray.SetTitle(title)
	}
	if !m.written || !slices.Equal(menu, m.menu) {
		m.tray.SetMenu(menu)
	}
	m.icon, m.title, m.menu, m.written = icon, title, menu, true
}

// onClick sends a menu click to the Controller. Failures are logged only.
func (m *MenuBar) onClick(kind itemKind) {
	var err error
	switch kind {
	case itemStart:
		err = m.controller.Start()
	case itemLoaf:
		err = m.controller.Pause()
	case itemWake:
		err = m.controller.Resume()
	case itemHop:
		err = m.controller.Skip()
	case itemQuit:
		m.controller.Quit()
	}
	if err != nil {
		m.logger.Error("menubar: menu action failed", "item", int(kind), "err", err)
	}
}
