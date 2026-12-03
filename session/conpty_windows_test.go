//go:build windows

package session

import (
	"errors"
	"testing"
	"time"

	"github.com/mengzhuo/govt"
	"github.com/mengzhuo/govt/pty"
	"github.com/mengzhuo/govt/pty/windows"
)

func TestSessionConPTYExit(t *testing.T) {
	tr, err := windows.Start(windows.Config{
		Command: "cmd.exe",
		Args:    []string{"/c", "exit", "3"},
		Cols:    80,
		Rows:    24,
	})
	if errors.Is(err, pty.ErrUnsupported) {
		t.Skip("ConPTY not available")
	}
	if err != nil {
		t.Fatal(err)
	}
	s := New(govt.New(govt.Options{Cols: 80, Rows: 24}))
	defer s.Close()
	if err := s.Attach(tr); err != nil {
		t.Fatal(err)
	}
	exited := make(chan Exit, 1)
	s.OnExit(func(e Exit) { exited <- e })
	select {
	case e := <-exited:
		if !e.Exited || e.Code != 3 {
			t.Fatalf("exit = %+v", e)
		}
	case <-time.After(10 * time.Second):
		_ = tr.Close()
		t.Fatal("OnExit timeout")
	}
	if got := s.Wait(); !got.Exited || got.Code != 3 {
		t.Fatalf("wait = %+v", got)
	}
}
