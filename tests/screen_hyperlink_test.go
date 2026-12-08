package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenHyperlinkStartEnd(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b]8;;http://example.com\x1b\\A\x1b]8;;\x1b\\B")
	if term.Cell(0, 0).Link == 0 {
		t.Fatal("A not linked")
	}
	if term.Cell(1, 0).Link != 0 {
		t.Fatal("B linked")
	}
}

func TestScreenHyperlinkReuse(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b]8;;http://example.com\x1b\\A\x1b]8;;\x1b\\")
	term.WriteString("\x1b]8;;http://example.com\x1b\\B")
	if a, b := term.Cell(0, 0).Link, term.Cell(1, 0).Link; a == 0 || a != b {
		t.Fatalf("links = %d %d", a, b)
	}
}

func TestScreenHyperlinkResize(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 10})
	term.WriteString("\x1b]8;;http://example.com\x1b\\A")
	term.Resize(10, 10)
	term.WriteString("B")
	if a, b := term.Cell(0, 0).Link, term.Cell(1, 0).Link; a == 0 || a != b {
		t.Fatalf("links = %d %d", a, b)
	}
}

func TestScreenHyperlinkExplicitID(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b]8;id=current;http://example.com\x1b\\A\x1b]8;;\x1b\\")
	term.WriteString("\x1b]8;id=current;http://example.com\x1b\\B")
	if a, b := term.Cell(0, 0).Link, term.Cell(1, 0).Link; a == 0 || a != b {
		t.Fatalf("links = %d %d", a, b)
	}
}
