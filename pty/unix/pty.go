//go:build !windows

package unix

import "github.com/mengzhuo/govt/pty"

// Open returns ErrUnsupported until the Unix backend is implemented.
func Open() (pty.Transport, error) { return nil, pty.ErrUnsupported }
