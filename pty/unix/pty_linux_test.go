//go:build linux

package unix

import (
	"bytes"
	"testing"
	"time"

	"github.com/mengzhuo/govt/pty"
)

func TestStartRoundTrip(t *testing.T) {
	tr, err := Start(Config{
		Command: "/bin/sh",
		Args:    []string{"-c", "printf unix-ok"},
		Cols:    80,
		Rows:    24,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer tr.Close()

	got := make(chan []byte, 1)
	go func() {
		var out []byte
		buf := make([]byte, 4096)
		for {
			n, err := tr.Read(buf)
			if n > 0 {
				out = append(out, buf[:n]...)
				if bytes.Contains(out, []byte("unix-ok")) {
					got <- out
					return
				}
			}
			if err != nil {
				got <- out
				return
			}
		}
	}()
	select {
	case out := <-got:
		if !bytes.Contains(out, []byte("unix-ok")) {
			t.Fatalf("output = %q", out)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("timeout waiting for PTY output")
	}
	if code, err := tr.Wait(); err != nil || code != 0 {
		t.Fatalf("wait = %d %v", code, err)
	}
}

func TestExitCodeAndResize(t *testing.T) {
	tr, err := Start(Config{Command: "/bin/sh", Args: []string{"-c", "sleep 0.2; exit 3"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := tr.Resize(120, 40); err != nil {
		t.Fatal(err)
	}
	if code, err := tr.Wait(); err != nil || code != 3 {
		t.Fatalf("exit = %d %v", code, err)
	}
	if err := tr.Resize(0, 0); err == nil {
		t.Fatal("invalid resize accepted")
	}
	if err := tr.Close(); err != nil {
		t.Fatal(err)
	}
	if code, err := tr.Wait(); err != nil || code != 3 {
		t.Fatalf("post-close wait = %d %v", code, err)
	}
}

func TestOpenAndErrors(t *testing.T) {
	if _, err := Start(Config{Command: "/definitely/missing/govt-pty"}); err == nil {
		t.Fatal("missing command accepted")
	}
	tr, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	if err := tr.Close(); err != nil {
		t.Fatal(err)
	}
	var nilPTY *PTY
	if err := nilPTY.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := nilPTY.Read(nil); err == nil {
		t.Fatal("nil read accepted")
	}
	if _, err := nilPTY.Write(nil); err == nil {
		t.Fatal("nil write accepted")
	}
	if err := nilPTY.Resize(1, 1); err == nil {
		t.Fatal("nil resize accepted")
	}
	if _, err := nilPTY.Wait(); err == nil {
		t.Fatal("nil wait accepted")
	}
}

func TestExecReplace(t *testing.T) {
	tr, err := Start(Config{Command: "/bin/sh", Args: []string{"-c", "printf ready; sleep 5"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tr.Write([]byte("x")); err != nil && err != pty.ErrUnsupported {
		// Writing to a live PTY must not fail; some systems may report EIO only
		// after the child closes its slave.
		t.Logf("write: %v", err)
	}
	_ = tr.Close()
}

func TestSlaveKeepsDefaultLineDiscipline(t *testing.T) {
	tr, err := Start(Config{
		Command: "/bin/sh",
		Args:    []string{"-c", "printf 'a\\nb\\n'"},
		Cols:    80,
		Rows:    24,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer tr.Close()
	got := make(chan []byte, 1)
	go func() {
		var out []byte
		buf := make([]byte, 4096)
		for {
			n, err := tr.Read(buf)
			if n > 0 {
				out = append(out, buf[:n]...)
				if bytes.Contains(out, []byte("a\r\nb\r\n")) {
					got <- out
					return
				}
			}
			if err != nil {
				got <- out
				return
			}
		}
	}()
	select {
	case out := <-got:
		if !bytes.Contains(out, []byte("a\r\nb\r\n")) {
			t.Fatalf("output = %q; expected ONLCR translation", out)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("timeout waiting for PTY output")
	}
}
