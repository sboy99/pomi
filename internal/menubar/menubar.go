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

// New returns a MenuBar for the platform tray. The bell window follows the
// Warn each session's state carries.
func New(c Controller, clk clock.Clock, logger *slog.Logger) *MenuBar {
	return newMenuBar(newTray(), c, clk, logger)
}

func newMenuBar(t tray, c Controller, clk clock.Clock, logger *slog.Logger) *MenuBar {
	return &MenuBar{
		tray:       t,
		controller: c,
		clock:      clk,
		logger:     logger,
		quit:       make(chan struct{}),
	}
}

// Run shows the menu bar item and blocks until Quit or Close. It returns at
// once if Close came first. It returns an
// error if the tray cannot start.
func (m *MenuBar) Run() error {
	select {
	case <-m.quit:
		return nil
	default:
	}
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
	if e.Kind == machine.EventSessionEnded && e.Stopped {
		m.state = machine.State{}
	}
	m.render()
	gen := m.gen
	m.mu.Unlock()
	if e.State.Status == machine.StatusDone && !e.Stopped {
		go m.revertAfterDone(gen)
	}
}

func (m *MenuBar) onReady() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ready = true
	m.render()
	select {
	case <-m.quit:
		m.tray.Quit() // Close ran before the tray was up
	default:
	}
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
	icon, title, menu := iconFor(m.state), titleFor(m.state, m.state.Warn), newMenuModel(m.state)
	if !m.written || icon != m.icon {
		m.tray.SetIcon(icon)
	}
	if !m.written || title != m.title {
		m.tray.SetTitle(title)
	}
	m.renderMenu(menu)
	m.icon, m.title, m.menu, m.written = icon, title, menu, true
}

// renderMenu updates the tray menu. When only labels changed it renames rows
// in place; any other change rebuilds the menu. Caller holds mu.
func (m *MenuBar) renderMenu(menu menuModel) {
	if m.written && slices.Equal(menu, m.menu) {
		return
	}
	if !m.written || !sameStructure(menu, m.menu) {
		m.tray.SetMenu(menu)
		return
	}
	for i := range menu {
		if menu[i].Label != m.menu[i].Label {
			m.tray.SetLabel(i, menu[i].Label)
		}
	}
}

// sameStructure reports whether a and b differ at most in row labels.
func sameStructure(a, b menuModel) bool {
	return slices.EqualFunc(a, b, func(x, y menuItem) bool {
		return x.Kind == y.Kind && x.Enabled == y.Enabled
	})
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
