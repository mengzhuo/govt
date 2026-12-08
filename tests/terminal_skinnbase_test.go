package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalSkinToneNonBase(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b[?2027h\"\U0001F3FF\"")
	if c := term.Cursor(); c.X != 4 {
		t.Fatalf("cursor = %+v", c)
	}
	if c := term.Cell(0, 0); c.Rune != '"' || c.Wide || c.CombiningLen() != 0 {
		t.Fatalf("quote = %+v", c)
	}
	if c := term.Cell(1, 0); c.Rune != '\U0001F3FF' || !c.Wide {
		t.Fatalf("skin = %+v", c)
	}
	if c := term.Cell(3, 0); c.Rune != '"' {
		t.Fatalf("quote2 = %+v", c)
	}
}
