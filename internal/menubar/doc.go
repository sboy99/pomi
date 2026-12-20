// Package menubar shows the live Pomi session in the macOS menu bar as plain
// text: a cat face and the timer in one title, plus a click menu that
// controls the session. There are no image files.
//
// # Faces
//
// The face alone carries the state:
//
//	idle, no session            o_o
//	running, pomo               0_0   0_0 18:42
//	running, doro               -_-   -_- 4:10
//	paused                      o_0   o_0 18:42
//	done (5 seconds, then idle) ^_^
//	last warn of a running phase O_O  O_O 0:30
//
// The title is padded on the right to Options.MinWidth so the item does not
// jump as digits change. A paused phase keeps its paused face even inside the
// warn window.
//
// # Threads
//
// macOS only allows a menu bar item to run on the main thread. Run therefore
// blocks the calling goroutine until Quit is chosen or Close is called, and the
// caller must call it from the main goroutine. Everything else, OnEvent and
// Close included, is safe from any goroutine.
//
// On other platforms Available reports false and Run returns an error.
//
// # Example
//
//	bar := menubar.New(controller, clock.NewReal(), logger, menubar.DefaultOptions())
//	session.Subscribe(bar) // MenuBar is a bus.Listener[machine.Event]
//	if menubar.Available() {
//		go func() { _ = serve() }() // everything else off the main thread
//		if err := bar.Run(); err != nil {
//			logger.Error("menu bar", "err", err)
//		}
//	}
package menubar
