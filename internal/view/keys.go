package view

import (
	"context"
	"io"

	"github.com/sboy99/pomi/internal/machine"
)

// Key bytes understood by Keys.
const (
	keySpace  = ' '
	keySkip   = 's'
	keyQuit   = 'q'
	keyCtrlC  = 3
	readChunk = 64
)

// Keys maps single key presses to Controller calls. Putting the terminal in
// raw mode is the caller's job; Keys only reads bytes.
type Keys struct {
	controller Controller
	in         io.Reader
}

// NewKeys returns Keys that read presses from in and drive controller.
func NewKeys(controller Controller, in io.Reader) *Keys {
	return &Keys{controller: controller, in: in}
}

// Listen handles key presses until a stop key is pressed or in is exhausted
// (it returns nil), or ctx is cancelled (it returns ctx.Err()). Controller
// errors, such as pausing an already paused session, never end listening.
//
// A read blocked on in cannot be interrupted, so its goroutine lingers until
// in yields or closes after Listen has returned.
func (k *Keys) Listen(ctx context.Context) error {
	chunks := k.read(ctx)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case chunk, ok := <-chunks:
			if !ok {
				return nil
			}
			for _, b := range chunk {
				if k.handle(b) {
					return nil
				}
			}
		}
	}
}

// read streams chunks from the reader until it fails or ctx is cancelled.
func (k *Keys) read(ctx context.Context) <-chan []byte {
	chunks := make(chan []byte)
	go func() {
		defer close(chunks)
		buf := make([]byte, readChunk)
		for {
			n, err := k.in.Read(buf)
			if n > 0 {
				chunk := append([]byte(nil), buf[:n]...)
				select {
				case chunks <- chunk:
				case <-ctx.Done():
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()
	return chunks
}

// handle runs the action for one key and reports whether it was a stop.
func (k *Keys) handle(b byte) bool {
	switch b {
	case keySpace:
		k.toggle()
	case keySkip:
		_ = k.controller.Skip()
	case keyQuit, keyCtrlC:
		_, _ = k.controller.Stop()
		return true
	}
	return false
}

// toggle resumes a paused session and pauses any other.
func (k *Keys) toggle() {
	state, err := k.controller.State()
	if err != nil {
		return
	}
	if state.Status == machine.StatusPaused {
		_ = k.controller.Resume()
		return
	}
	_ = k.controller.Pause()
}
