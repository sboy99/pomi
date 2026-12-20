package ipc

import (
	"errors"
	"fmt"
	"strings"

	"github.com/sboy99/pomi/internal/machine"
)

// Code is a stable, wire-level error identifier.
type Code string

// Error codes.
const (
	CodeNotRunning      Code = "not_running"
	CodeAlreadyRunning  Code = "already_running"
	CodeAlreadyPaused   Code = "already_paused"
	CodeNotPaused       Code = "not_paused"
	CodeInvalid         Code = "invalid"
	CodeVersionMismatch Code = "version_mismatch"
	CodeInternal        Code = "internal"
)

// IsValid reports whether c is a known code.
func (c Code) IsValid() bool {
	switch c {
	case CodeNotRunning, CodeAlreadyPaused, CodeNotPaused, CodeAlreadyRunning,
		CodeInvalid, CodeVersionMismatch, CodeInternal:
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

// mappedError carries a message that already contains its machine error's
// text, so it is not repeated.
type mappedError struct {
	message string
	err     error
}

func (e *mappedError) Error() string { return e.message }
func (e *mappedError) Unwrap() error { return e.err }

// machineErrors is the single mapping between codes and machine errors.
var machineErrors = []struct {
	code Code
	err  error
}{
	{CodeNotRunning, machine.ErrNotRunning},
	{CodeAlreadyPaused, machine.ErrAlreadyPaused},
	{CodeNotPaused, machine.ErrNotPaused},
	{CodeAlreadyRunning, machine.ErrAlreadyRunning},
	{CodeInvalid, machine.ErrInvalidSettings},
}

// CodeOf returns the wire code for err: the mapped code for a machine error,
// the code of an *Error, and CodeInternal for anything else.
func CodeOf(err error) Code {
	for _, m := range machineErrors {
		if errors.Is(err, m.err) {
			return m.code
		}
	}
	if ie, ok := errors.AsType[*Error](err); ok {
		return ie.Code
	}
	return CodeInternal
}

// ErrorFromCode returns the machine error for a mapped code, wrapped with
// message when it adds detail. Any other code becomes an *Error carrying code
// and message.
func ErrorFromCode(code Code, message string) error {
	for _, m := range machineErrors {
		if m.code != code {
			continue
		}
		if message == "" || message == m.err.Error() {
			return m.err
		}
		if strings.Contains(message, m.err.Error()) {
			return &mappedError{message: message, err: m.err}
		}
		return fmt.Errorf("%w: %s", m.err, message)
	}
	return &Error{Code: code, Message: message}
}
