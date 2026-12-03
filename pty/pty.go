// Package pty defines a transport for a pseudo-terminal or other byte stream.
// It deliberately does not import the govt core.
package pty

import (
	"errors"
	"io"
)

// ErrUnsupported is returned by platform backends that are not implemented.
var ErrUnsupported = errors.New("pty: unsupported on this platform")

// Transport is a resizable bidirectional terminal byte stream. Wait returns
// the child exit code after the stream ends.
type Transport interface {
	io.ReadWriteCloser
	Resize(cols, rows int) error
	Wait() (int, error)
}
