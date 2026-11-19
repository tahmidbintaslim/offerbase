// Package apperr defines error classes that handlers map to HTTP statuses.
package apperr

import "errors"

type Kind int

const (
	KindInvalid Kind = iota + 1
	KindNotFound
	KindConflict
	KindForbidden
	KindUnauthorized
	KindRateLimited
	KindUpstream      // a third-party service failed (HTTP 502)
	KindUnavailable   // a feature is not configured on this server (HTTP 503)
	KindTooLarge      // HTTP 413
	KindUnsupported   // unsupported media type (HTTP 415)
	KindUnprocessable // well-formed input the server can't act on (HTTP 422)
)

// Error is a client-facing error: Msg is safe to show to the caller.
type Error struct {
	Kind Kind
	Msg  string
}

func (e *Error) Error() string { return e.Msg }

var (
	ErrNotFound     = &Error{KindNotFound, "not found"}
	ErrConflict     = &Error{KindConflict, "conflict"}
	ErrForbidden    = &Error{KindForbidden, "forbidden"}
	ErrUnauthorized = &Error{KindUnauthorized, "authentication required"}
)

// New returns a client-facing error with a custom message.
func New(kind Kind, msg string) error { return &Error{kind, msg} }

// Invalid reports bad client input (HTTP 400).
func Invalid(msg string) error { return &Error{KindInvalid, msg} }

// IsInvalid reports whether err is an Invalid error and returns its message.
func IsInvalid(err error) (string, bool) {
	var e *Error
	if errors.As(err, &e) && e.Kind == KindInvalid {
		return e.Msg, true
	}
	return "", false
}
