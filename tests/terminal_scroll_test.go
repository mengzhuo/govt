package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalScrollUp(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\r\nGHI\x1b[2;2H\x1b[S")
	if got := screenText(term, true); got != "DEF\nGHI" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cursor(); c.X != 1 || c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestTerminalScrollUpHyperlink(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\n")
	term.WriteString("\x1b]8;;http://example.com\x1b\\DEF\x1b]8;;\x1b\\")
	term.WriteString("\r\nGHI\x1b[2;2H\x1b[S")
	if got := screenText(term, true); got != "DEF\nGHI" {
		t.Fatalf("text = %q", got)
	}
	for x := 0; x < 3; x++ {
		if term.Cell(x, 0).Link == 0 {
			t.Fatalf("link missing at %d", x)
		}
	}
}

func TestTerminalScrollUpRegion(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\r\nGHI")
	term.WriteString("\x1b[2;3r\x1b[1;1H\x1b[S")
	if got := screenText(term, true); got != "ABC\nGHI" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalScrollDown(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\r\nGHI\x1b[2;2H\x1b[T")
	if got := screenText(term, true); got != "\nABC\nDEF\nGHI" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cursor(); c.X != 1 || c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestTerminalScrollUpColumns(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC123\r\nDEF456\r\nGHI789")
	term.WriteString("\x1b[?69h\x1b[2;4s\x1b[2;2H\x1b[S")
	if got := screenText(term, true); got != "AEF423\nDHI756\nG   89" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cursor(); c.X != 1 || c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestTerminalScrollDownColumns(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC123\r\nDEF456\r\nGHI789")
	term.WriteString("\x1b[?69h\x1b[2;4s\x1b[2;2H\x1b[T")
	if got := screenText(term, true); got != "A   23\nDBC156\nGEF489\n HI7" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalScrollDownHyperlink(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b]8;;http://example.com\x1b\\ABC\x1b]8;;\x1b\\")
	term.WriteString("\r\nDEF\r\nGHI\x1b[2;2H\x1b[T")
	if got := screenText(term, true); got != "\nABC\nDEF\nGHI" {
		t.Fatalf("text = %q", got)
	}
	for x := 0; x < 3; x++ {
		if term.Cell(x, 1).Link == 0 {
			t.Fatalf("link missing at %d", x)
		}
	}
}

func TestTerminalScrollDownOutside(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\r\nGHI")
	term.WriteString("\x1b[3;4r\x1b[2;2H\x1b[T")
	if got := screenText(term, true); got != "ABC\nDEF\n\nGHI" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalScrollPendingWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1;5HA\x1b[2;5HB\x1b[3;5HC\x1b[S")
	term.WriteString("X")
	if got := screenText(term, true); got != "    B\n    C\n\nX" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalScrollFullRegion(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("top\x1b[5;1HABCDE")
	term.WriteString("\x1b[2;5r\x1b[4S")
	if got := screenText(term, true); got != "top" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalScrollNoHistory(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5, MaxScrollback: -1})
	term.WriteString("AAAAA\r\nBBBBB\r\nCCCCC\x1b[S")
	if got := screenText(term, true); got != "BBBBB\nCCCCC" {
		t.Fatalf("text = %q", got)
	}
	term.ScrollToRow(0)
	if got := screenText(term, true); got != "BBBBB\nCCCCC" {
		t.Fatalf("top = %q", got)
	}
}

func TestTerminalScrollNoHistoryTopMargin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5, MaxScrollback: -1})
	term.WriteString("AAAAA\r\nBBBBB\r\nCCCCC\r\nDDDDD")
	term.WriteString("\x1b[2;5r\x1b[S")
	if got := screenText(term, true); got != "AAAAA\nCCCCC\nDDDDD" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalScrollNoHistoryColumns(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5, MaxScrollback: -1})
	term.WriteString("AAAAABBBBB\r\nCCCCCDDDDD\r\nEEEEEFFFFF")
	term.WriteString("\x1b[?69h\x1b[2;6s\x1b[S")
	if got := screenText(term, true); got != "ACCCCDBBBB\nCEEEEFDDDD\nE     FFFF" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalScrollTopNoHistory(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5, MaxScrollback: -1})
	term.WriteString("A\r\nB\r\nC\r\nD\r\nE")
	term.WriteString("\x1b[1;3r\x1b[S")
	if got := screenText(term, true); got != "B\nC\n\nD\nE" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalScrollUpPendingWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1;5HA\x1b[2;5HB\x1b[3;5HC\x1b[SX")
	if got := screenText(term, true); got != "    B\n    C\n\nX" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalScrollFullBothMargins(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("top\x1b[5;1HABCDE")
	term.WriteString("\x1b[?69h\x1b[2;5r\x1b[2;4s\x1b[4S")
	if got := screenText(term, true); got != "top\n\n\n\nA   E" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalScrollCreatesHistory(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5, MaxScrollback: 10})
	term.WriteString("AAAAA\r\nBBBBB\r\nCCCCC\r\nDDDDD\r\nEEEEE\x1b[S")
	if got := screenText(term, true); got != "BBBBB\nCCCCC\nDDDDD\nEEEEE" {
		t.Fatalf("active = %q", got)
	}
	term.ScrollToRow(0)
	if got := viewportText(term); got != "AAAAA\nBBBBB\nCCCCC\nDDDDD\nEEEEE" {
		t.Fatalf("history = %q", got)
	}
}

func TestTerminalScrollDownOutsideRegion(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\r\nGHI\x1b[3;4r\x1b[2;2H\x1b[T")
	if got := screenText(term, true); got != "ABC\nDEF\n\nGHI" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalScrollDownOutsideColumns(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC123\r\nDEF456\r\nGHI789")
	term.WriteString("\x1b[?69h\x1b[2;4s\x1b[1;1H\x1b[T")
	if got := screenText(term, true); got != "A   23\nDBC156\nGEF489\n HI7" {
		t.Fatalf("text = %q", got)
	}
}
