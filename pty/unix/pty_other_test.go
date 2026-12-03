//go:build !windows && !linux

package unix

import (
	"errors"
	"testing"

	"github.com/mengzhuo/govt/pty"
)

func TestOpenUnsupported(t *testing.T) {
	tr, err := Open()
	if tr != nil || !errors.Is(err, pty.ErrUnsupported) {
		t.Fatalf("Open = %v %v", tr, err)
	}
}
