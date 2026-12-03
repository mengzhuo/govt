package session

import (
	"strings"
	"testing"
	"time"

	"github.com/mengzhuo/govt"
	"github.com/mengzhuo/govt/render"
)

func TestSessionRedrawAndSnapshot(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 2})
	s := New(term)
	defer s.Close()
	frames := make(chan render.Frame, 4)
	cancel := s.Subscribe(func(f render.Frame) {
		_ = s.Snapshot() // must not deadlock: callbacks run outside the lock
		frames <- f
	})
	if _, err := s.WriteString("hi"); err != nil {
		t.Fatal(err)
	}
	select {
	case f := <-frames:
		if f.Rows[0].Text() != "hi" {
			t.Fatalf("frame = %q", f.Rows[0].Text())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no redraw")
	}
	if got := s.Snapshot().Rows[0].Text(); got != "hi" {
		t.Fatalf("snapshot = %q", got)
	}
	cancel()
	if _, err := s.WriteString("!"); err != nil {
		t.Fatal(err)
	}
}

func TestSessionResponses(t *testing.T) {
	s := New(nil)
	defer s.Close()
	if _, err := s.WriteString("\x1b[5n"); err != nil {
		t.Fatal(err)
	}
	if got := string(s.Responses()); got != "\x1b[0n" {
		t.Fatalf("responses = %q", got)
	}
}

func TestSessionReadFrom(t *testing.T) {
	s := New(govt.New(govt.Options{Cols: 10, Rows: 2}))
	defer s.Close()
	if err := s.FeedFrom(strings.NewReader("streamed")); err != nil {
		t.Fatal(err)
	}
	if got := s.Snapshot().Rows[0].Text(); got != "streamed" {
		t.Fatalf("snapshot = %q", got)
	}
}
