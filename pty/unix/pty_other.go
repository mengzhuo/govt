//go:build !windows && !linux

package unix

import "github.com/mengzhuo/govt/pty"

// Open returns ErrUnsupported on Unix platforms without a PTY backend.
func Open() (pty.Transport, error) { return nil, pty.ErrUnsupported }
