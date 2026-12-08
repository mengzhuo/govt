package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalEraseDisplayComplete(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1mAAAA\x1b[2J")
	if !term.Screen().Pen().Has(AttrBold) {
		t.Fatalf("pen = %+v", term.Screen().Pen())
	}
	if c := term.Cursor(); c.X != 4 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := screenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}
