package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalVS16NextLine(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 5})
	term.WriteString("\x1b[?2027h\x1b[1;3H#\uFE0F")
	if c := term.Cursor(); c.X != 2 || c.Y != 1 || c.PendingWrap {
		t.Fatalf("cursor = %+v", c)
	}
	if c := term.Cell(2, 0); !c.Cont {
		t.Fatalf("spacer head = %+v", c)
	}
	if c := term.Cell(0, 1); c.Rune != '#' || !c.Wide {
		t.Fatalf("wide = %+v", c)
	}
	if !term.Cell(1, 1).Cont {
		t.Fatalf("tail = %+v", term.Cell(1, 1))
	}
}

func TestTerminalVS16NextLineLink(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 5})
	term.WriteString("\x1b[?2027h\x1b]8;;http://example.com\x1b\\\x1b[1;3H#\uFE0F")
	if c := term.Cell(2, 0); !c.Cont || c.Link == 0 {
		t.Fatalf("spacer head = %+v", c)
	}
	if c := term.Cell(0, 1); c.Rune != '#' || !c.Wide || c.Link == 0 {
		t.Fatalf("wide = %+v", c)
	}
	if c := term.Cell(1, 1); !c.Cont || c.Link == 0 {
		t.Fatalf("tail = %+v", c)
	}
}
