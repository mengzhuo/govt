package session

import (
	"errors"
	"testing"
	"time"

	"github.com/mengzhuo/govt"
	"github.com/mengzhuo/govt/render"
)

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("boom") }

func TestSessionResizeAndFeedError(t *testing.T) {
	s := New(govt.New(govt.Options{Cols: 10, Rows: 2}))
	defer s.Close()

	cancel := s.Subscribe(nil)
	cancel()
	s.Resize(20, 4)
	if cols, rows := s.Snapshot().Cols, s.Snapshot().Height; cols != 20 || rows != 4 {
		t.Fatalf("resize = %dx%d", cols, rows)
	}

	frames := make(chan render.Frame, 1)
	cancel = s.Subscribe(func(f render.Frame) { frames <- f })
	defer cancel()
	s.Resize(30, 5)
	select {
	case f := <-frames:
		if f.Cols != 30 || f.Height != 5 {
			t.Fatalf("frame size = %dx%d", f.Cols, f.Height)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("resize did not publish")
	}

	if err := s.FeedFrom(failingReader{}); err == nil {
		t.Fatal("FeedFrom error swallowed")
	}
}
