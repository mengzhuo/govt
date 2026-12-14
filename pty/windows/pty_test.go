//go:build windows

package windows

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/mengzhuo/govt/pty"
)

func TestConPTYRoundTrip(t *testing.T) {
	tr, err := Start(Config{
		Command: "cmd.exe",
		Args:    []string{"/c", "echo", "conpty-ok"},
		Cols:    80,
		Rows:    24,
	})
	if errors.Is(err, pty.ErrUnsupported) {
		t.Skip("ConPTY not available")
	}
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
				if bytes.Contains(out, []byte("conpty-ok")) {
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
		if !bytes.Contains(out, []byte("conpty-ok")) {
			t.Fatalf("output = %q", out)
		}
	case <-time.After(10 * time.Second):
		_ = tr.Close()
		t.Fatal("timeout waiting for ConPTY output")
	}
}

func TestConPTYResize(t *testing.T) {
	tr, err := Start(Config{
		Command: "cmd.exe",
		Args:    []string{"/c", "timeout", "/t", "5"},
		Cols:    80,
		Rows:    24,
	})
	if errors.Is(err, pty.ErrUnsupported) {
		t.Skip("ConPTY not available")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer tr.Close()
	if err := tr.Resize(120, 40); err != nil {
		t.Fatal(err)
	}
}

func TestConPTYWrite(t *testing.T) {
	tr, err := Start(Config{Command: "cmd.exe", Args: []string{"/Q"}})
	if errors.Is(err, pty.ErrUnsupported) {
		t.Skip("ConPTY not available")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer tr.Close()
	if _, err := tr.Write([]byte("echo conpty-write\r\n")); err != nil {
		t.Fatal(err)
	}
	got := make(chan []byte, 1)
	go func() {
		buf := make([]byte, 4096)
		var out []byte
		for {
			n, err := tr.Read(buf)
			if n > 0 {
				out = append(out, buf[:n]...)
				if bytes.Contains(out, []byte("conpty-write")) {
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
		if !bytes.Contains(out, []byte("conpty-write")) {
			t.Fatalf("output = %q", out)
		}
	case <-time.After(10 * time.Second):
		_ = tr.Close()
		t.Fatal("timeout waiting for ConPTY write output")
	}
}

func TestConPTYErrors(t *testing.T) {
	if _, err := Start(Config{Command: "definitely-not-a-real-command-xyz"}); err == nil {
		t.Fatal("missing command accepted")
	}
	tr, err := Start(Config{Command: "cmd.exe", Args: []string{"/c", "timeout", "/t", "5"}})
	if errors.Is(err, pty.ErrUnsupported) {
		t.Skip("ConPTY not available")
	}
	if err != nil {
		t.Fatal(err)
	}
	if err := tr.Resize(0, 0); err == nil {
		t.Fatal("invalid resize accepted")
	}
	if err := tr.Resize(40000, 10); err == nil {
		t.Fatal("oversized resize accepted")
	}
	if _, err := tr.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := tr.Close(); err != nil {
		t.Fatal(err)
	}
	if err := tr.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := tr.Read(make([]byte, 1)); err == nil {
		t.Fatal("read after close accepted")
	}
	if _, err := tr.Write([]byte("x")); err == nil {
		t.Fatal("write after close accepted")
	}
	if err := tr.Resize(80, 24); err == nil {
		t.Fatal("resize after close accepted")
	}
}

func TestConPTYOpenAndNil(t *testing.T) {
	tr, err := Open()
	if errors.Is(err, pty.ErrUnsupported) {
		t.Skip("ConPTY not available")
	}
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
	if !strings.Contains(hresultErr("x", 0x80004005).Error(), "HRESULT") {
		t.Fatal("hresult error")
	}
	closePC(0)
}

func TestConPTYStartErrors(t *testing.T) {
	if _, err := Start(Config{Command: "cmd.exe", Args: []string{"bad\x00arg"}}); err == nil {
		t.Fatal("NUL arg accepted")
	}
	if _, err := Start(Config{Command: "cmd.exe", Dir: "bad\x00dir"}); err == nil {
		t.Fatal("NUL dir accepted")
	}
	if _, err := Start(Config{Command: "cmd.exe", Args: []string{"/c", "exit"}, Dir: "Z:\\definitely-missing-dir"}); err == nil {
		t.Fatal("missing dir accepted")
	}
	tr, err := Start(Config{
		Command: "cmd.exe",
		Args:    []string{"/c", "exit", "0"},
		Env:     []string{"GOVT_CONPTY_TEST=1"},
		Dir:     ".",
	})
	if errors.Is(err, pty.ErrUnsupported) {
		t.Skip("ConPTY not available")
	}
	if err != nil {
		t.Fatal(err)
	}
	_ = tr.Close()
}

func TestConPTYWait(t *testing.T) {
	tr, err := Start(Config{Command: "cmd.exe", Args: []string{"/c", "exit", "3"}})
	if errors.Is(err, pty.ErrUnsupported) {
		t.Skip("ConPTY not available")
	}
	if err != nil {
		t.Fatal(err)
	}
	code, err := tr.Wait()
	if err != nil {
		t.Fatal(err)
	}
	if code != 3 {
		t.Fatalf("exit code = %d", code)
	}
	if err := tr.Close(); err != nil {
		t.Fatal(err)
	}
	code, err = tr.Wait()
	if err != nil || code != 3 {
		t.Fatalf("post-close wait = %d %v", code, err)
	}
}

func TestConPTYConcurrentWaitClose(t *testing.T) {
	tr, err := Start(Config{Command: "cmd.exe", Args: []string{"/c", "timeout", "/t", "5"}})
	if errors.Is(err, pty.ErrUnsupported) {
		t.Skip("ConPTY not available")
	}
	if err != nil {
		t.Fatal(err)
	}
	type result struct {
		code int
		err  error
	}
	wait := make(chan result, 1)
	go func() {
		code, err := tr.Wait()
		wait <- result{code, err}
	}()
	time.Sleep(100 * time.Millisecond)
	if err := tr.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case r := <-wait:
		if r.err != nil {
			t.Fatalf("wait error = %v", r.err)
		}
		code, err := tr.Wait()
		if err != nil || code != r.code {
			t.Fatalf("repeat wait = %d %v, first = %d", code, err, r.code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Wait did not return after Close")
	}
}
