package ipc

import "github.com/sboy99/pomi/internal/machine"

// Version is the protocol version carried in every request and response.
const Version = 1

// Action is a command a client asks the daemon to run.
type Action string

// Actions.
const (
	ActionPause  Action = "pause"
	ActionResume Action = "resume"
	ActionSkip   Action = "skip"
	ActionStop   Action = "stop"
	ActionState  Action = "state"
)

// IsValid reports whether a is a known action.
func (a Action) IsValid() bool {
	switch a {
	case ActionPause, ActionResume, ActionSkip, ActionStop, ActionState:
		return true
	}
	return false
}

// Request is one client message.
type Request struct {
	Version int    `json:"v"`
	Action  Action `json:"action"`
}

// NewRequest returns a current-version request for a.
func NewRequest(a Action) Request { return Request{Version: Version, Action: a} }

// Response is the daemon's reply to one Request.
type Response struct {
	Version int            `json:"v"`
	OK      bool           `json:"ok"`
	State   *machine.State `json:"state,omitempty"`
	Error   *Error         `json:"error,omitempty"`
}

// OKResponse returns a success response, optionally carrying state.
func OKResponse(state *machine.State) Response {
	return Response{Version: Version, OK: true, State: state}
}

// ErrorResponse returns a failure response describing err.
func ErrorResponse(err error) Response {
	return Response{Version: Version, Error: &Error{Code: CodeOf(err), Message: err.Error()}}
}

// Err returns the error a response reports, or nil when it succeeded.
func (r Response) Err() error {
	if r.OK || r.Error == nil {
		return nil
	}
	return ErrorFromCode(r.Error.Code, r.Error.Message)
}
