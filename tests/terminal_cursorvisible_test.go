package govt_test

import . "github.com/mengzhuo/govt"

import (
	"fmt"
	"slices"
	"testing"
)

func TestTerminalCursorVisible(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l")
	if term.Cursor().Visible {
		t.Fatal("cursor visible")
	}
	term.WriteString("\x1b[?25h")
	if !term.Cursor().Visible {
		t.Fatal("cursor hidden")
	}
}

func TestTerminalCursorVisibleSave(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b7\x1b[?25h\x1b8")
	if term.Cursor().Visible {
		t.Fatal("cursor visible after restore")
	}
}

func TestTerminalCursorVisibleReset(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l")
	term.Reset()
	if !term.Cursor().Visible {
		t.Fatal("cursor hidden after reset")
	}
}

func TestTerminalCursorVisibleAlt(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b[?1049h\x1b[?1049l")
	if term.Cursor().Visible {
		t.Fatal("cursor visible after alt")
	}
}

func TestTerminalCursorVisibleAlt47(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b[?47h\x1b[?25h\x1b[?47l")
	if term.Cursor().Visible {
		t.Fatal("cursor visible after 47")
	}
}

func TestTerminalCursorVisibleAlt1047(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b[?1047h\x1b[?25h\x1b[?1047l")
	if term.Cursor().Visible {
		t.Fatal("cursor visible after 1047")
	}
}

func TestTerminalCursorVisibleAlt1049(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b[?1049h\x1b[?25h\x1b[?1049l")
	if term.Cursor().Visible {
		t.Fatal("cursor visible after 1049")
	}
}

func TestTerminalCursorVisibleRestoreNoSave(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b8")
	if term.Cursor().Visible {
		t.Fatal("cursor visible")
	}
}

func TestTerminalCursorVisibleSoftReset(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b[!p")
	if !term.Cursor().Visible {
		t.Fatal("cursor hidden after soft reset")
	}
}

func TestTerminalCursorVisibleSoftSaved(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b7\x1b[?25h\x1b[!p\x1b8")
	if term.Cursor().Visible {
		t.Fatal("cursor visible after restore")
	}
}

func TestTerminalCursorVisibilityCallback(t *testing.T) {
	var got []bool
	term := New(Options{Callbacks: Callbacks{CursorVisibility: func(visible bool) {
		got = append(got, visible)
	}}})
	term.WriteString("\x1b[?25l\x1b[?25h")
	if want := []bool{false, true}; !slices.Equal(got, want) {
		t.Fatalf("callback = %v, want %v", got, want)
	}
	if !term.Cursor().Visible {
		t.Fatal("cursor should be visible after the net-zero toggle")
	}

	// Repeating the current value is not a transition. The later hide/show
	// pair must still be reported in order.
	got = nil
	term.WriteString("\x1b[?25h\x1b[?25l\x1b[?25l\x1b[?25h")
	if want := []bool{false, true}; !slices.Equal(got, want) {
		t.Fatalf("callback after repeats = %v, want %v", got, want)
	}
	if !term.Cursor().Visible {
		t.Fatal("cursor should be visible at the end")
	}
}

func TestTerminalCursorVisibilityCallbackOrder(t *testing.T) {
	var events []string
	term := New(Options{Callbacks: Callbacks{
		CursorVisibility: func(visible bool) {
			events = append(events, fmt.Sprintf("cursor:%t", visible))
		},
		SynchronizedOutput: func(on bool) {
			events = append(events, fmt.Sprintf("sync:%t", on))
		},
	}})
	term.WriteString("\x1b[?2026h\x1b[?25l\x1b[?25h\x1b[?2026l")
	want := []string{"sync:true", "cursor:false", "cursor:true", "sync:false"}
	if !slices.Equal(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}
