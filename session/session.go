// Package session serializes access to a govt.Terminal and dispatches immutable
// redraw snapshots. It does not start processes or depend on a PTY.
package session

import (
	"io"
	"sync"

	"github.com/mengzhuo/govt"
	"github.com/mengzhuo/govt/render"
)

// Session makes a terminal safe for a UI and an input producer to share.
// Call Close when done to stop the redraw dispatcher.
type Session struct {
	mu   sync.Mutex
	term *govt.Terminal

	subMu sync.Mutex
	subs  map[int]func(render.Frame)
	next  int

	notify chan render.Frame
	done   chan struct{}
	wg     sync.WaitGroup
	once   sync.Once
}

// New wraps term. A nil term creates a default 80x24 terminal.
func New(term *govt.Terminal) *Session {
	if term == nil {
		term = govt.New(govt.Options{})
	}
	s := &Session{
		term:   term,
		subs:   make(map[int]func(render.Frame)),
		notify: make(chan render.Frame, 1),
		done:   make(chan struct{}),
	}
	s.wg.Add(1)
	go s.loop()
	return s
}

// Close stops the redraw dispatcher. It does not close the terminal.
func (s *Session) Close() {
	s.once.Do(func() { close(s.done) })
	s.wg.Wait()
}

// Write feeds bytes under the session lock and queues a coalesced redraw.
func (s *Session) Write(p []byte) (int, error) {
	s.mu.Lock()
	n, err := s.term.Write(p)
	var f render.Frame
	if s.hasSubscribers() {
		f = render.Capture(s.term)
	}
	s.mu.Unlock()
	s.publish(f)
	return n, err
}

// WriteString is Write for a string.
func (s *Session) WriteString(v string) (int, error) { return s.Write([]byte(v)) }

// Resize changes the terminal size and queues a coalesced redraw.
func (s *Session) Resize(cols, rows int) {
	s.mu.Lock()
	s.term.Resize(cols, rows)
	var f render.Frame
	if s.hasSubscribers() {
		f = render.Capture(s.term)
	}
	s.mu.Unlock()
	s.publish(f)
}

// Snapshot returns a frame captured under the session lock.
func (s *Session) Snapshot() render.Frame {
	s.mu.Lock()
	defer s.mu.Unlock()
	return render.Capture(s.term)
}

// Responses returns and clears pending terminal responses under the lock.
func (s *Session) Responses() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.term.TakeResponses()
}

// Subscribe registers a redraw callback. The returned function unsubscribes.
// Callbacks are called by the session dispatcher, outside the terminal lock.
func (s *Session) Subscribe(fn func(render.Frame)) func() {
	if fn == nil {
		return func() {}
	}
	s.subMu.Lock()
	id := s.next
	s.next++
	s.subs[id] = fn
	s.subMu.Unlock()
	return func() {
		s.subMu.Lock()
		delete(s.subs, id)
		s.subMu.Unlock()
	}
}

// FeedFrom reads transport bytes and feeds them to the terminal until EOF.
// It is safe to run in a goroutine; callers own the transport lifecycle.
func (s *Session) FeedFrom(r io.Reader) error {
	buf := make([]byte, 4096)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			if _, werr := s.Write(buf[:n]); werr != nil {
				return werr
			}
		}
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}

func (s *Session) hasSubscribers() bool {
	s.subMu.Lock()
	defer s.subMu.Unlock()
	return len(s.subs) > 0
}

func (s *Session) publish(f render.Frame) {
	if f.Rows == nil || !s.hasSubscribers() {
		return
	}
	for {
		select {
		case s.notify <- f:
			return
		default:
			select {
			case <-s.notify:
			default:
			}
		}
	}
}

func (s *Session) loop() {
	defer s.wg.Done()
	for {
		select {
		case f := <-s.notify:
			s.dispatch(f)
		case <-s.done:
			return
		}
	}
}

func (s *Session) dispatch(f render.Frame) {
	s.subMu.Lock()
	callbacks := make([]func(render.Frame), 0, len(s.subs))
	for _, fn := range s.subs {
		callbacks = append(callbacks, fn)
	}
	s.subMu.Unlock()
	for _, fn := range callbacks {
		fn(f)
	}
}
