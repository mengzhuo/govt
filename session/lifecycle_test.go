package session

import (
	"bytes"
	"errors"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/mengzhuo/govt"
)

type fakeTransport struct {
	r       *io.PipeReader
	w       *io.PipeWriter
	waitCh  chan struct{}
	resizes [][2]int
	sent    bytes.Buffer
	code    int
	mu      sync.Mutex
	closed  bool
}

func newFakeTransport(code int) *fakeTransport {
	r, w := io.Pipe()
	return &fakeTransport{r: r, w: w, code: code, waitCh: make(chan struct{})}
}

func (f *fakeTransport) Read(p []byte) (int, error) { return f.r.Read(p) }

func (f *fakeTransport) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return 0, io.ErrClosedPipe
	}
	return f.sent.Write(p)
}

func (f *fakeTransport) Close() error {
	f.mu.Lock()
	if f.closed {
		f.mu.Unlock()
		return nil
	}
	f.closed = true
	close(f.waitCh)
	f.mu.Unlock()
	_ = f.r.Close()
	_ = f.w.Close()
	return nil
}

func (f *fakeTransport) Resize(cols, rows int) error {
	f.mu.Lock()
	f.resizes = append(f.resizes, [2]int{cols, rows})
	f.mu.Unlock()
	return nil
}

func (f *fakeTransport) Wait() (int, error) {
	<-f.waitCh
	return f.code, nil
}

func (f *fakeTransport) output() []byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]byte(nil), f.sent.Bytes()...)
}

func waitFor(t *testing.T, what string, fn func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if fn() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %s", what)
}

func TestAttachedTransportLifecycle(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 2})
	s := New(term)
	tr := newFakeTransport(7)
	if err := s.Attach(tr); err != nil {
		t.Fatal(err)
	}
	if got := s.Snapshot().Cols; got != 10 {
		t.Fatalf("cols = %d", got)
	}
	exited := make(chan Exit, 1)
	s.SetOnExit(func(e Exit) { exited <- e })

	if _, err := tr.w.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "terminal output", func() bool { return s.Snapshot().Rows[0].Text() == "hello" })

	if err := s.SendString("typed"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "queued send", func() bool { return bytes.Contains(tr.output(), []byte("typed")) })

	if _, err := tr.w.Write([]byte("\x1b[5n")); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "query response", func() bool { return bytes.Contains(tr.output(), []byte("\x1b[0n")) })

	if err := s.Resize(12, 3); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "transport resize", func() bool {
		tr.mu.Lock()
		defer tr.mu.Unlock()
		return len(tr.resizes) > 0 && tr.resizes[len(tr.resizes)-1] == [2]int{12, 3}
	})

	if err := tr.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case e := <-exited:
		if !e.Exited || e.Code != 7 {
			t.Fatalf("exit = %+v", e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("OnExit not called")
	}
	if got := s.Wait(); !got.Exited || got.Code != 7 {
		t.Fatalf("Wait = %+v", got)
	}
	s.Close()
}

func TestSendErrors(t *testing.T) {
	s := New(nil)
	defer s.Close()
	if err := s.Send([]byte("x")); err != ErrNoTransport {
		t.Fatalf("no transport = %v", err)
	}
	tr := newFakeTransport(0)
	if err := s.Attach(tr); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200; i++ {
		if err := s.Send([]byte("x")); err == ErrQueueFull {
			break
		}
	}
	s.Close()
	if err := s.Send([]byte("x")); err == nil {
		t.Fatal("send after close accepted")
	}
}

func TestSessionNoTransportAndAttachTwice(t *testing.T) {
	s := New(nil)
	called := false
	s.OnExit(func(Exit) { called = true })
	s.Close()
	if s.Exit().Exited {
		t.Fatal("no-transport session reported exit")
	}
	if got := s.Wait(); got.Exited {
		t.Fatalf("wait = %+v", got)
	}
	if called {
		t.Fatal("OnExit called without process")
	}
	if err := s.Attach(newFakeTransport(0)); err != ErrClosed {
		t.Fatalf("attach after close = %v", err)
	}

	s = New(nil)
	tr1 := newFakeTransport(0)
	if err := s.Attach(tr1); err != nil {
		t.Fatal(err)
	}
	if err := s.Attach(newFakeTransport(0)); err != ErrAlreadyAttached {
		t.Fatalf("second attach = %v", err)
	}
	s.Close()
}

func TestSetOnExitAfterExit(t *testing.T) {
	s := New(nil)
	tr := newFakeTransport(4)
	if err := s.Attach(tr); err != nil {
		t.Fatal(err)
	}
	_ = tr.Close()
	if e := s.Wait(); e.Code != 4 || !e.Exited {
		t.Fatalf("exit = %+v", e)
	}
	ch := make(chan Exit, 1)
	s.OnExit(func(e Exit) { ch <- e })
	select {
	case e := <-ch:
		if e.Code != 4 {
			t.Fatalf("callback = %+v", e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("late OnExit not called")
	}
	s.Close()
}

func TestSetOnExitReplacementAfterExit(t *testing.T) {
	s := New(nil)
	tr := newFakeTransport(5)
	if err := s.Attach(tr); err != nil {
		t.Fatal(err)
	}
	first := make(chan Exit, 1)
	s.OnExit(func(e Exit) { first <- e })
	_ = tr.Close()
	select {
	case <-first:
	case <-time.After(2 * time.Second):
		t.Fatal("initial OnExit not called")
	}
	second := make(chan Exit, 1)
	s.OnExit(func(e Exit) { second <- e })
	select {
	case e := <-second:
		if e.Code != 5 || !e.Exited {
			t.Fatalf("replacement exit = %+v", e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("replacement OnExit not called")
	}
	s.Close()
}

func TestResizeRejectsInvalidSize(t *testing.T) {
	s := New(govt.New(govt.Options{Cols: 10, Rows: 3}))
	defer s.Close()
	if err := s.Resize(0, 5); !errors.Is(err, govt.ErrInvalidSize) {
		t.Fatalf("resize 0x5 = %v", err)
	}
	if err := s.Resize(5, -1); !errors.Is(err, govt.ErrInvalidSize) {
		t.Fatalf("resize 5x-1 = %v", err)
	}
	if f := s.Snapshot(); f.Cols != 10 || f.Height != 3 {
		t.Fatalf("terminal resized by invalid request: %dx%d", f.Cols, f.Height)
	}
}

func TestAttachCloseRace(t *testing.T) {
	for i := 0; i < 50; i++ {
		s := New(govt.New(govt.Options{Cols: 4, Rows: 2}))
		tr := newFakeTransport(0)
		start := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			_ = s.Attach(tr)
		}()
		go func() {
			defer wg.Done()
			<-start
			s.Close()
		}()
		close(start)
		done := make(chan struct{})
		go func() {
			wg.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("Attach/Close deadlocked")
		}
		s.Close()
	}
}
