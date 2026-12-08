package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalPrintHyperlink(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b]8;;http://example.com\x1b\\123456")
	var id uint32
	for x := 0; x < 6; x++ {
		c := term.Cell(x, 0)
		if c.Link == 0 {
			t.Fatalf("cell %d no link", x)
		}
		if x == 0 {
			id = c.Link
		} else if c.Link != id {
			t.Fatalf("cell %d id %d != %d", x, c.Link, id)
		}
	}
}

func TestTerminalPrintHyperlinkOverwrite(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b]8;;http://example.com\x1b\\123456")
	term.WriteString("\x1b[1;1H123456")
	for x := 0; x < 6; x++ {
		if term.Cell(x, 0).Link == 0 {
			t.Fatalf("cell %d no link", x)
		}
	}
}

func TestTerminalPrintHyperlinkEnd(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b]8;;http://example.com\x1b\\123\x1b]8;;\x1b\\456")
	for x := 0; x < 3; x++ {
		if term.Cell(x, 0).Link == 0 {
			t.Fatalf("cell %d no link", x)
		}
	}
	for x := 3; x < 6; x++ {
		if term.Cell(x, 0).Link != 0 {
			t.Fatalf("cell %d link = %d", x, term.Cell(x, 0).Link)
		}
	}
}

func TestTerminalPrintHyperlinkChange(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b]8;;http://one.example.com\x1b\\123")
	term.WriteString("\x1b]8;;http://two.example.com\x1b\\456")
	id1 := term.Cell(0, 0).Link
	id2 := term.Cell(3, 0).Link
	if id1 == 0 || id2 == 0 || id1 == id2 {
		t.Fatalf("ids %d %d", id1, id2)
	}
}

func TestTerminalOverwriteHyperlink(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b]8;;http://one.example.com\x1b\\123")
	term.WriteString("\x1b[1;1H\x1b]8;;\x1b\\456")
	for x := 0; x < 3; x++ {
		if term.Cell(x, 0).Link != 0 {
			t.Fatalf("cell %d link = %d", x, term.Cell(x, 0).Link)
		}
	}
}

func TestTerminalWideHyperlinkEdge(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b]8;;http://example.com\x1b\\\x1b[1;10H中")
	if c := term.Cursor(); c.X != 2 || c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
	if c := term.Cell(9, 0); !c.Cont || c.Link == 0 {
		t.Fatalf("spacer = %+v", c)
	}
	if c := term.Cell(0, 1); c.Rune != '中' || !c.Wide || c.Link == 0 {
		t.Fatalf("wide = %+v", c)
	}
	if c := term.Cell(1, 1); !c.Cont || c.Link == 0 {
		t.Fatalf("tail = %+v", c)
	}
}
