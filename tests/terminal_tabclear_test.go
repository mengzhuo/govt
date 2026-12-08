package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalTabClearSingle(t *testing.T) {
	term := New(Options{Cols: 30, Rows: 5})
	term.WriteString("\t\x1b[0g\x1b[1;1H\t")
	if c := term.Cursor(); c.X != 16 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestTerminalTabClearAll(t *testing.T) {
	term := New(Options{Cols: 30, Rows: 5})
	term.WriteString("\x1b[3g\x1b[1;1H\t")
	if c := term.Cursor(); c.X != 29 {
		t.Fatalf("cursor = %+v", c)
	}
}
