package govt

import "unsafe"

// CopyCursorFrom copies the cursor from another terminal. Both terminals are
// locked together in address order so opposite-direction copies cannot deadlock.
func (t *Terminal) CopyCursorFrom(other *Terminal) {
	t.copyCursorFrom(other, true)
}

// CopyCursorFromHyperlink copies a cursor and optionally its active hyperlink.
func (t *Terminal) CopyCursorFromHyperlink(other *Terminal, copyHyperlink bool) {
	t.copyCursorFrom(other, copyHyperlink)
}

func (t *Terminal) copyCursorFrom(other *Terminal, copyHyperlink bool) {
	if t == nil || other == nil {
		return
	}
	if t == other {
		t.mu.Lock()
		defer t.mu.Unlock()
		t.lockedCopyCursorFromHyperlink(other, copyHyperlink)
		return
	}
	if uintptr(unsafe.Pointer(t)) < uintptr(unsafe.Pointer(other)) {
		t.mu.Lock()
		other.mu.Lock()
		defer other.mu.Unlock()
		defer t.mu.Unlock()
	} else {
		other.mu.Lock()
		t.mu.Lock()
		defer t.mu.Unlock()
		defer other.mu.Unlock()
	}
	t.lockedCopyCursorFromHyperlink(other, copyHyperlink)
}
