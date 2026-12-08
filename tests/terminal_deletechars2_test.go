package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalDeleteCharsOutside(t *testing.T) {
	term := New(Options{Cols: 6, Rows: 10})
	term.WriteString("ABC123")
	scr := term.Screen()
	scr.SetScrollMargins(2, 4)
	if !term.Cursor().PendingWrap {
		t.Fatal("pending")
	}
	term.WriteString("\x1b[2P")
	if !term.Cursor().PendingWrap {
		t.Fatal("delete cleared pending outside margins")
	}
	if got := screenText(term, true); got != "ABC123" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalDeleteCharsInside(t *testing.T) {
	term := New(Options{Cols: 6, Rows: 10})
	term.WriteString("ABC123\x1b[1;4H")
	scr := term.Screen()
	scr.SetScrollMargins(2, 4)
	term.WriteString("\x1b[P")
	if got := screenText(term, true); got != "ABC2 3" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalDeleteCharsMoreHalf(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("ABCDE\x1b[1;1H\x1b[3P")
	if got := screenText(term, true); got != "DE" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalDeleteCharsMoreWidth(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("ABCDE\x1b[1;1H\x1b[100P")
	if got := screenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalDeleteCharsBG(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[48:2::255:0:0mABCDE\x1b[1;1H\x1b[2P")
	if got := term.Cell(4, 0).Style.BG; got != RGBColor(255, 0, 0) {
		t.Fatalf("bg = %v", got)
	}
}

func TestTerminalDeleteCharsWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("ABCDE\x1b[P")
	if term.Cursor().PendingWrap {
		t.Fatal("pending remains")
	}
}
