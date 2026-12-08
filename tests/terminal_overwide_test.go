package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalOverWideCorruption(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	for i := 0; i < 10; i++ {
		term.WriteString("中")
	}
	term.WriteString("\x1b[2;1HA")
	if c := term.Cell(0, 1); c.Wide || c.Cont {
		t.Fatalf("row1 head = %+v", c)
	}
	if c := term.Cell(8, 0); !c.Wide {
		t.Fatalf("row0 wide = %+v", c)
	}
	if c := term.Cell(9, 0); !c.Cont {
		t.Fatalf("row0 tail = %+v", c)
	}
}

func TestTerminalOverWideTail(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("橋\x1b[1;2HX")
	if c := term.Cell(0, 0); c.Rune != 0 || c.Wide || c.Cont {
		t.Fatalf("head = %+v", c)
	}
	if c := term.Cell(1, 0); c.Rune != 'X' || c.Wide || c.Cont {
		t.Fatalf("tail = %+v", c)
	}
	if got := screenText(term, true); got != " X" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalOverWideBold(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b[1m😀\x1b[1;1H\x1b[0mA")
	if c := term.Cell(0, 0); c.Rune != 'A' || c.Style.Has(AttrBold) || c.Wide {
		t.Fatalf("cell = %+v", c)
	}
	if c := term.Cell(1, 0); c.Rune != 0 || c.Wide {
		t.Fatalf("tail = %+v", c)
	}
}

func TestTerminalOverWideBackground(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b[48:2::255:0:0m😀\x1b[1;1H\x1b[0mA")
	if c := term.Cell(0, 0); c.Rune != 'A' || c.Style.BG != ColorDefault || c.Wide {
		t.Fatalf("cell = %+v", c)
	}
}
