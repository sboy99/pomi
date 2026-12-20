package ipc

import (
	"errors"

	"github.com/sboy99/pomi/internal/machine"
)

// Code is a stable, wire-level error identifier.
type Code string

// Error codes.
const (
	CodeNotRunning      Code = "not_running"
	CodeAlreadyPaused   Code = "already_paused"
	CodeNotPaused       Code = "not_paused"
	CodeAlreadyRunning  Code = "already_running"
	CodeInvalidSettings Code = "invalid_settings"
	CodeBadRequest      Code = "bad_request"
	CodeInternal        Code = "internal"
)

// IsValid reports whether c is a known code.
func (c Code) IsValid() bool {
	switch c {
	case CodeNotRunning, CodeAlreadyPaused, CodeNotPaused, CodeAlreadyRunning,
		CodeInvalidSettings, CodeBadRequest, CodeInternal:
		return true
	}
	return false
}

// Error is an error reported over the wire that has no machine equivalent.
type Error struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return string(e.Code) + ": " + e.Message }

// machineErrors is the single mapping between codes and machine errors.
var machineErrors = []struct {
	code Code
	err  error
}{
	{CodeNotRunning, machine.ErrNotRunning},
	{CodeAlreadyPaused, machine.ErrAlreadyPaused},
	{CodeNotPaused, machine.ErrNotPaused},
	{CodeAlreadyRunning, machine.ErrAlreadyRunning},
	{CodeInvalidSettings, machine.ErrInvalidSettings},
}

// CodeOf returns the wire code for err: the mapped code for a machine error,
// the code of an *Error, and CodeInternal for anything else.
func CodeOf(err error) Code {
	for _, m := range machineErrors {
		if errors.Is(err, m.err) {
			return m.code
		}
	}
	var ie *Error
	if errors.As(err, &ie) {
		return ie.Code
	}
	return CodeInternal
}

// ErrorFromCode returns the machine error for a mapped code. Any other code
// becomes an *Error carrying code and message.
func ErrorFromCode(code Code, message string) error {
	for _, m := range machineErrors {
		if m.code == code {
			return m.err
		}
	}
	return &Error{Code: code, Message: message}
}
