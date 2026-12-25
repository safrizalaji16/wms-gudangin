package util

import (
	"errors"
	"fmt"
)

// Error kinds. The API layer maps each kind to an HTTP status; anything else is
// treated as an internal error and its detail is logged, never returned.
var (
	ErrInvalid      = errors.New("permintaan tidak valid")
	ErrNotFound     = errors.New("data tidak ditemukan")
	ErrConflict     = errors.New("data bertentangan dengan kondisi saat ini")
	ErrUnauthorized = errors.New("sesi tidak valid, silakan login kembali")
	ErrForbidden    = errors.New("anda tidak memiliki akses untuk tindakan ini")
)

// clientError pairs an error kind with a message that is safe to show to users.
type clientError struct {
	kind    error
	message string
}

func (e *clientError) Error() string { return e.message }

func (e *clientError) Unwrap() error { return e.kind }

func Invalid(format string, args ...any) error {
	return &clientError{kind: ErrInvalid, message: fmt.Sprintf(format, args...)}
}

func NotFound(format string, args ...any) error {
	return &clientError{kind: ErrNotFound, message: fmt.Sprintf(format, args...)}
}

func Conflict(format string, args ...any) error {
	return &clientError{kind: ErrConflict, message: fmt.Sprintf(format, args...)}
}

func Unauthorized(format string, args ...any) error {
	return &clientError{kind: ErrUnauthorized, message: fmt.Sprintf(format, args...)}
}
