package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalAltCursorCopy47(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("AB\x1b[?47hC\x1b[?47lD")
	if got := viewportText(term); got != "AB D" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalAltCursorCopy1047(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("AB\x1b[?1047hC\x1b[?1047lD")
	if got := viewportText(term); got != "AB D" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalAltCursorCopy1049(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("AB\x1b[?1049hC\x1b[?1049lD")
	if got := viewportText(term); got != "ABD" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalAlt1049Clear(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("[?1049hA[?1049l[?1049h")
	if got := viewportText(term); got != "" {
		t.Fatalf("text = %q", got)
	}
}
