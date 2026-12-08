package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalBackIndex(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 3})
	term.WriteString("\x1b[2;6H\x1b6")
	if c := term.Cursor(); c.X != 4 || c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
	term.WriteString("\x1b[?69h\x1b[3;6s\x1b[1;2H\x1b6")
	if c := term.Cursor(); c.X != 0 {
		t.Fatalf("left = %+v", c)
	}
	term.WriteString("\x1b6")
	if c := term.Cursor(); c.X != 0 {
		t.Fatalf("edge = %+v", c)
	}
}

func TestTerminalBackIndexScroll(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 5})
	term.WriteString(" abcde\r\n fghij\r\n klmno\r\n pqrst\r\n uvwxy")
	term.WriteString("\x1b[?69h\x1b[3;5s\x1b[2;4r\x1b[3;3H\x1b6")
	if c := term.Cursor(); c.X != 2 || c.Y != 2 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := screenText(term, true); got != " abcde\n f ghj\n k lmo\n p qrt\n uvwxy" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalForwardIndex(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 3})
	term.WriteString("\x1b[2;5H\x1b9")
	if c := term.Cursor(); c.X != 5 || c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
	term.WriteString("\x1b[?69h\x1b[3;6s\x1b[1;8H\x1b9")
	if c := term.Cursor(); c.X != 7 {
		t.Fatalf("right = %+v", c)
	}
}

func TestTerminalForwardIndexScroll(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 5})
	term.WriteString(" abcde\r\n fghij\r\n klmno\r\n pqrst\r\n uvwxy")
	term.WriteString("\x1b[?69h\x1b[3;5s\x1b[2;4r\x1b[3;5H\x1b9")
	if c := term.Cursor(); c.X != 4 || c.Y != 2 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := screenText(term, true); got != " abcde\n fhi j\n kmn o\n prs t\n uvwxy" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalForwardIndexEdge(t *testing.T) {
	term := New(Options{Cols: 4, Rows: 2})
	term.WriteString("abcd\x1b9")
	if c := term.Cursor(); c.X != 3 || c.PendingWrap {
		t.Fatalf("cursor = %+v", c)
	}
	if got := screenText(term, true); got != "bcd" {
		t.Fatalf("text = %q", got)
	}
}
