package ipc

import (
	"errors"

	"github.com/sboy99/pomi/internal/machine"
)

// Version is the protocol version carried in every request and response.
const Version = 1

// Action is a command a client asks the daemon to run.
type Action string

// Actions.
const (
	ActionPing     Action = "ping"
	ActionStart    Action = "start"
	ActionPause    Action = "pause"
	ActionResume   Action = "resume"
	ActionSkip     Action = "skip"
	ActionStop     Action = "stop"
	ActionStatus   Action = "status"
	ActionShutdown Action = "shutdown"
)

// IsValid reports whether a is a known action.
func (a Action) IsValid() bool {
	switch a {
	case ActionPing, ActionStart, ActionPause, ActionResume, ActionSkip, ActionStop, ActionStatus, ActionShutdown:
		return true
	}
	return false
}

// Request is one client message.
type Request struct {
	Version int    `json:"v"`
	Action  Action `json:"action"`
	// Settings, Hush and NoNotify are only used by ActionStart.
	Settings *machine.Settings `json:"settings,omitempty"`
	Hush     bool              `json:"hush,omitempty"`
	NoNotify bool              `json:"no_notify,omitempty"`
}

// NewRequest returns a current-version request for a.
func NewRequest(a Action) Request { return Request{Version: Version, Action: a} }

// NewStartRequest returns a current-version start request.
func NewStartRequest(s machine.Settings, hush, noNotify bool) Request {
	return Request{Version: Version, Action: ActionStart, Settings: &s, Hush: hush, NoNotify: noNotify}
}

// Response is the daemon's reply to one Request.
type Response struct {
	Version int            `json:"v"`
	OK      bool           `json:"ok"`
	Code    Code           `json:"code,omitempty"`
	Error   string         `json:"error,omitempty"`
	State   *machine.State `json:"state,omitempty"`
}

// OKResponse returns a success response, carrying state for every action except ping and shutdown, which pass nil.
func OKResponse(state *machine.State) Response {
	return Response{Version: Version, OK: true, State: state}
}

// ErrorResponse returns a failure response describing err.
func ErrorResponse(err error) Response {
	return Response{Version: Version, Code: CodeOf(err), Error: wireMessage(err)}
}

// wireMessage is the text sent for err: an *Error contributes only its
// Message, because the code travels separately.
func wireMessage(err error) string {
	var ie *Error
	if errors.As(err, &ie) && ie == err {
		return ie.Message
	}
	return err.Error()
}

// Err returns the error a response reports, or nil when it succeeded.
func (r Response) Err() error {
	if r.OK {
		return nil
	}
	return ErrorFromCode(r.Code, r.Error)
}
