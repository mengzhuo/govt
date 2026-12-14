// Package session serializes access to a govt.Terminal and dispatches immutable
// redraw snapshots. It does not start processes or import a PTY backend.
package session

import (
	"errors"
	"io"
	"sync"
	"unsafe"

	"github.com/mengzhuo/govt"
	"github.com/mengzhuo/govt/render"
)

var (
	// ErrClosed is returned after Close or an exited attached process.
	ErrClosed = errors.New("session: closed")
	// ErrNoTransport is returned by Send before Attach.
	ErrNoTransport = errors.New("session: no transport")
	// ErrQueueFull is returned when the bounded send queue is full.
	ErrQueueFull = errors.New("session: send queue full")
	// ErrAlreadyAttached is returned when Attach is called twice.
	ErrAlreadyAttached = errors.New("session: transport already attached")
)

// Transport is the subset of a PTY/process transport used by Session.
type Transport interface {
	io.ReadWriteCloser
	Resize(cols, rows int) error
	// Wait returns the child exit code once the process has exited.
	Wait() (int, error)
}

// Exit describes a finished attached process.
type Exit struct {
	Err    error
	Code   int
	Exited bool
}

// Session makes a terminal safe for a UI and an input producer to share.
// Call Close when done to stop the redraw dispatcher and attached transport.
type Session struct {
	tr          Transport
	done        chan struct{}
	onExit      *exitHandler
	sendCh      chan []byte
	exitCh      chan struct{}
	subs        map[int]func(render.Frame)
	notify      chan render.Frame
	term        *govt.Terminal
	exit        Exit
	wg          sync.WaitGroup
	ioWG        sync.WaitGroup
	next        int
	dispatchBuf []func(render.Frame)
	exitOne     sync.Once
	closeOne    sync.Once
	stateMu     sync.Mutex
	exitMu      sync.Mutex
	subMu       sync.RWMutex
	mu          sync.RWMutex
	closed      bool
}

// exitHandler makes a callback fire at most once per registration, even if
// the exit races with SetOnExit.
type exitHandler struct {
	fn   func(Exit)
	once sync.Once
}

func (h *exitHandler) fire(e Exit) {
	if h == nil || h.fn == nil || !e.Exited {
		return
	}
	h.once.Do(func() { go h.fn(e) })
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
		exitCh: make(chan struct{}),
	}
	s.wg.Add(1)
	go s.loop()
	return s
}

// Close stops the redraw dispatcher, closes an attached transport, and waits
// for its helper goroutines. It is safe to call more than once.
// Close waits for the redraw dispatcher, so it must not be called from a
// Subscribe callback. SetOnExit callbacks run on their own goroutine and may
// call Close.
func (s *Session) Close() {
	if s == nil {
		return
	}
	s.shutdown(nil)
	s.ioWG.Wait()
	s.wg.Wait()
}

// Attach connects a transport and starts streaming child output into the
// terminal and queued host input into the child.
func (s *Session) Attach(tr Transport) error {
	if s == nil || tr == nil {
		return ErrNoTransport
	}
	// Keep the lock order used by Write and Resize: mu before stateMu.
	s.mu.Lock()
	s.stateMu.Lock()
	if s.closed {
		s.stateMu.Unlock()
		s.mu.Unlock()
		return ErrClosed
	}
	select {
	case <-s.done:
		s.stateMu.Unlock()
		s.mu.Unlock()
		return ErrClosed
	default:
	}
	if s.tr != nil {
		s.stateMu.Unlock()
		s.mu.Unlock()
		return ErrAlreadyAttached
	}
	cols, rows := s.term.Size()
	s.tr = tr
	s.sendCh = make(chan []byte, 128)
	// Account for the helper goroutines before releasing stateMu so Close
	// cannot finish its ioWG.Wait before they are registered.
	s.ioWG.Add(3)
	s.stateMu.Unlock()
	s.mu.Unlock()
	_ = tr.Resize(cols, rows)
	go s.readLoop(tr)
	go s.writeLoop(tr)
	go s.waitLoop(tr)
	return nil
}

// Send queues bytes for the attached child without blocking. The returned
// error is ErrNoTransport, ErrClosed, or ErrQueueFull.
func (s *Session) Send(p []byte) error {
	if len(p) == 0 {
		return nil
	}
	ch, err := s.ready()
	if err != nil {
		return err
	}
	return s.queue(ch, append([]byte(nil), p...))
}

func (s *Session) ready() (chan []byte, error) {
	s.stateMu.Lock()
	tr, ch, closed := s.tr, s.sendCh, s.closed
	s.stateMu.Unlock()
	if tr == nil {
		return nil, ErrNoTransport
	}
	if closed {
		return nil, ErrClosed
	}
	return ch, nil
}

func (s *Session) queue(ch chan []byte, buf []byte) error {
	select {
	case ch <- buf:
		return nil
	case <-s.done:
		return ErrClosed
	default:
		return ErrQueueFull
	}
}

// SendString is Send for a string.
func (s *Session) SendString(v string) error {
	if len(v) == 0 {
		return nil
	}
	ch, err := s.ready()
	if err != nil {
		return err
	}
	return s.queue(ch, []byte(v))
}

// SetOnExit registers a process-exit callback. The callback runs in its own
// goroutine, outside Session locks, so it may call Snapshot or Close.
func (s *Session) SetOnExit(fn func(Exit)) {
	if s == nil {
		return
	}
	var h *exitHandler
	if fn != nil {
		h = &exitHandler{fn: fn}
	}
	s.exitMu.Lock()
	s.onExit = h
	exit, done := s.exit, s.exit.Exited
	s.exitMu.Unlock()
	if done && exit.Exited {
		h.fire(exit)
	}
}

// OnExit is an alias for SetOnExit.
func (s *Session) OnExit(fn func(Exit)) { s.SetOnExit(fn) }

// Wait blocks until the attached process exits or the session closes.
func (s *Session) Wait() Exit {
	if s == nil {
		return Exit{}
	}
	<-s.exitCh
	return s.Exit()
}

// Exit returns the current exit state without blocking.
func (s *Session) Exit() Exit {
	if s == nil {
		return Exit{}
	}
	s.exitMu.Lock()
	defer s.exitMu.Unlock()
	if !s.exit.Exited {
		return Exit{}
	}
	return s.exit
}

// Write feeds bytes under the session lock and queues a coalesced redraw.
// Terminal query responses are queued to the attached transport.
func (s *Session) Write(p []byte) (int, error) {
	s.mu.Lock()
	n, err := s.term.Write(p)
	var f render.Frame
	var responses []byte
	s.stateMu.Lock()
	attached := s.tr != nil
	s.stateMu.Unlock()
	if s.hasSubscribers() {
		f = render.Capture(s.term)
	}
	if attached {
		responses = s.term.TakeResponses()
	}
	s.mu.Unlock()
	s.publish(f)
	if len(responses) > 0 {
		if serr := s.Send(responses); serr != nil && err == nil {
			err = serr
		}
	}
	return n, err
}

// WriteString is Write for a string.
func (s *Session) WriteString(v string) (int, error) {
	if len(v) == 0 {
		return s.Write(nil)
	}
	return s.Write(unsafe.Slice(unsafe.StringData(v), len(v)))
}

// Resize changes the terminal and attached transport size and queues a
// coalesced redraw.
func (s *Session) Resize(cols, rows int) error {
	if cols < 1 || rows < 1 {
		return govt.ErrInvalidSize
	}
	s.mu.Lock()
	s.term.Resize(cols, rows)
	var f render.Frame
	if s.hasSubscribers() {
		f = render.Capture(s.term)
	}
	s.stateMu.Lock()
	tr := s.tr
	s.stateMu.Unlock()
	s.mu.Unlock()
	s.publish(f)
	if tr != nil {
		return tr.Resize(cols, rows)
	}
	return nil
}

// Snapshot returns a frame captured under the session lock.
func (s *Session) Snapshot() render.Frame {
	s.mu.RLock()
	defer s.mu.RUnlock()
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
// A callback must not call Close, because Close waits for the dispatcher.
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

func (s *Session) readLoop(tr Transport) {
	defer s.ioWG.Done()
	buf := make([]byte, 4096)
	for {
		n, err := tr.Read(buf)
		if n > 0 {
			_, _ = s.Write(buf[:n])
		}
		if err != nil {
			s.shutdown(err)
			return
		}
	}
}

func (s *Session) waitLoop(tr Transport) {
	defer s.ioWG.Done()
	_, err := tr.Wait()
	s.shutdown(err)
}

func (s *Session) writeLoop(tr Transport) {
	defer s.ioWG.Done()
	for {
		select {
		case p := <-s.sendCh:
			if _, err := tr.Write(p); err != nil {
				s.shutdown(err)
				return
			}
		case <-s.done:
			return
		}
	}
}

func (s *Session) shutdown(cause error) {
	s.closeOne.Do(func() {
		s.stateMu.Lock()
		s.closed = true
		tr := s.tr
		s.stateMu.Unlock()

		close(s.done)
		var code int
		var werr error
		exited := tr != nil
		if tr != nil {
			_ = tr.Close()
			code, werr = tr.Wait()
		}
		if cause == nil {
			cause = werr
		}
		s.setExit(Exit{Code: code, Err: cause, Exited: exited})
	})
}

func (s *Session) setExit(e Exit) {
	s.exitMu.Lock()
	s.exit = e
	s.exitMu.Unlock()
	s.exitOne.Do(func() { close(s.exitCh) })
	s.fireExit(e)
}

func (s *Session) fireExit(e Exit) {
	s.exitMu.Lock()
	h := s.onExit
	s.exitMu.Unlock()
	h.fire(e)
}

func (s *Session) hasSubscribers() bool {
	s.subMu.RLock()
	defer s.subMu.RUnlock()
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
	s.subMu.RLock()
	s.dispatchBuf = s.dispatchBuf[:0]
	for _, fn := range s.subs {
		s.dispatchBuf = append(s.dispatchBuf, fn)
	}
	s.subMu.RUnlock()
	for _, fn := range s.dispatchBuf {
		fn(f)
	}
}
