package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalInvalidVS15Emoji(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b[?2027h🧠\uFE0E")
	if c := term.Cursor(); c.X != 2 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	c := term.Cell(0, 0)
	if c.Rune != '🧠' || !c.Wide || c.CombiningLen() != 0 {
		t.Fatalf("cell = %+v", c)
	}
	if !term.Cell(1, 0).Cont {
		t.Fatalf("tail = %+v", term.Cell(1, 0))
	}
}

func TestTerminalInvalidVS15ZWJ(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b[?2027h👩\uFE0E\u200D👦")
	if c := term.Cursor(); c.X != 2 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	c := term.Cell(0, 0)
	if c.Rune != '👩' || !c.Wide {
		t.Fatalf("cell = %+v", c)
	}
	joined := false
	for _, r := range c.CombiningRunes() {
		if r == '\u200D' || r == '👦' {
			joined = true
		}
	}
	if !joined {
		t.Fatalf("ZWJ sequence missing: %+v", c.CombiningRunes())
	}
}
