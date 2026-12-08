package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalHyperlinkExplicitIDReuse(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	term.WriteString("\x1b]8;id=foo;https://a\x1b\\A\x1b]8;;\x1b\\\x1b]8;id=foo;https://a\x1b\\B\x1b]8;;\x1b\\")
	a, b := term.Cell(0, 0).Link, term.Cell(1, 0).Link
	if a == 0 || a != b {
		t.Fatalf("links = %d %d", a, b)
	}
}

func TestTerminalHyperlinkInterleaved(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	term.WriteString("\x1b]8;id=foo;https://a\x1b\\A\x1b]8;;\x1b\\")
	term.WriteString("\x1b]8;id=bar;https://b\x1b\\B\x1b]8;;\x1b\\")
	term.WriteString("\x1b]8;id=foo;https://a\x1b\\C\x1b]8;;\x1b\\")
	a, b, c := term.Cell(0, 0).Link, term.Cell(1, 0).Link, term.Cell(2, 0).Link
	if a == 0 || b == 0 || c != a || c == b {
		t.Fatalf("links = %d %d %d", a, b, c)
	}
}

func TestTerminalHyperlinkNoIDReuse(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	term.WriteString("\x1b]8;;https://a\x1b\\A\x1b]8;;\x1b\\\x1b]8;;https://a\x1b\\B\x1b]8;;\x1b\\")
	a, b := term.Cell(0, 0).Link, term.Cell(1, 0).Link
	if a == 0 || a != b {
		t.Fatalf("links = %d %d", a, b)
	}
}

func TestTerminalHyperlinkNoIDChange(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	term.WriteString("\x1b]8;;https://a\x1b\\A\x1b]8;;\x1b\\\x1b]8;;https://b\x1b\\B\x1b]8;;\x1b\\")
	a, b := term.Cell(0, 0).Link, term.Cell(1, 0).Link
	if a == 0 || b == 0 || a == b {
		t.Fatalf("links = %d %d", a, b)
	}
}

func TestTerminalHyperlinkUTF8(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	term.WriteString("\x1b]8;;https://例え.example/😀\x1b\\A\x1b]8;;\x1b\\")
	id := term.Cell(0, 0).Link
	if id == 0 || term.HyperlinkURI(id) != "https://例え.example/😀" {
		t.Fatalf("id=%d uri=%q", id, term.HyperlinkURI(id))
	}
}
