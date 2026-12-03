package govt

import "testing"

// Ghostty: "Terminal: resize resets synchronized output"
func TestGhosttyTerminalResizeSync(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?2026h")
	if !term.SynchronizedOutput() {
		t.Fatal("sync not enabled")
	}
	term.Resize(10, 5)
	if term.SynchronizedOutput() {
		t.Fatal("sync not reset")
	}
}

// Ghostty: "Terminal: resize rejects zero dimensions before mutation"
func TestGhosttyTerminalResizeZero(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	if err := term.ResizeExact(0, 5); err != ErrInvalidSize {
		t.Fatalf("cols zero = %v", err)
	}
	if err := term.ResizeExact(10, 0); err != ErrInvalidSize {
		t.Fatalf("rows zero = %v", err)
	}
	if cols, rows := term.Size(); cols != 10 || rows != 5 {
		t.Fatalf("size = %d,%d", cols, rows)
	}
}
