// Package menubar shows the live Pomi session in the macOS menu bar: the
// system timer symbol and, while a session runs or is paused, the time in
// monospaced digits, like the system clock items. A click menu controls the
// session.
//
// # Title
//
// The text is m:ss or mm:ss. By default it is not padded, like the system
// timer; Options.MinWidth pads it on the left with non-breaking spaces for a
// fixed width.
// Idle shows the symbol alone. Paused shows the frozen time.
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
