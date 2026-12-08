package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalCarriageReturnLeft(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?69h\x1b[3;5s\x1b[1;1H\r")
	if c := term.Cursor(); c.X != 0 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestTerminalCarriageReturnOrigin(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?69h\x1b[3;5s\x1b[?6h\x1b[1;5H\r")
	if c := term.Cursor(); c.X != 2 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestTerminalCarriageReturnRight(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?69h\x1b[3;5s\x1b[1;7H\r")
	if c := term.Cursor(); c.X != 2 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestTerminalCarriageReturnPending2(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\r")
	if c := term.Cursor(); c.PendingWrap || c.X != 0 {
		t.Fatalf("cursor = %+v", c)
	}
}
