package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalLinefeedCR(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("hello\r\nworld")
	if got := screenText(term, false); got != "hello\nworld" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cursor(); c.X != 5 || c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestTerminalLinefeedPending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 80})
	term.WriteString("hello")
	if !term.Cursor().PendingWrap {
		t.Fatal("pending wrap")
	}
	term.WriteString("\n")
	if term.Cursor().PendingWrap {
		t.Fatal("LF did not clear pending wrap")
	}
}

func TestTerminalLinefeedMode(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("\x1b[20h123456\nX")
	if got := screenText(term, false); got != "123456\nX" {
		t.Fatalf("LNM = %q", got)
	}
}

func TestTerminalCarriageReturnPending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 80})
	term.WriteString("hello\r")
	if term.Cursor().PendingWrap {
		t.Fatal("CR did not clear pending wrap")
	}
}

func TestTerminalCarriageReturnMargins(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 80})
	term.WriteString("\x1b[?69h\x1b[3s\x1b[?6h")
	term.WriteString("\r")
	if c := term.Cursor(); c.X != 2 {
		t.Fatalf("origin CR = %+v", c)
	}
	term = New(Options{Cols: 5, Rows: 80})
	term.WriteString("\x1b[?69h\x1b[3s")
	term.WriteString("\x1b[2G\r")
	if c := term.Cursor(); c.X != 0 {
		t.Fatalf("left CR = %+v", c)
	}
	term = New(Options{Cols: 5, Rows: 80})
	term.WriteString("\x1b[?69h\x1b[3s")
	term.WriteString("\x1b[4G\r")
	if c := term.Cursor(); c.X != 2 {
		t.Fatalf("right CR = %+v", c)
	}
}

func TestGhostyyTerminalBackspace(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("hello\by")
	if got := screenText(term, false); got != "helly" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalTabs(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.WriteString("1\t\t\t\t")
	if c := term.Cursor(); c.X != 19 {
		t.Fatalf("tabs = %+v", c)
	}
	term = New(Options{Cols: 20, Rows: 5})
	term.WriteString("\x1b[9GX\x1b[10G\tA")
	if got := screenText(term, false); got != "        X       A" {
		t.Fatalf("tabstop = %q", got)
	}
}

func TestTerminalTabsBack(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.WriteString("\x1b[20G")
	for _, want := range []int{16, 8, 0, 0} {
		term.WriteString("\x1b[Z")
		if c := term.Cursor(); c.X != want {
			t.Fatalf("back want %d = %+v", want, c)
		}
	}
}

func TestTerminalTabsBackTabstop(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.WriteString("\x1b[1;9HX\x1b[1;9H\x1b[ZA")
	if got := screenText(term, true); got != "A       X" {
		t.Fatalf("text = %q", got)
	}
}
