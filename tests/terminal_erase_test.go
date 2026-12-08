package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalEraseCharsSimple(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\x1b[1G\x1b[2X")
	term.WriteString("X")
	if got := screenText(term, false); got != "X C" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalEraseCharsMin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\x1b[1G\x1b[0X")
	term.WriteString("X")
	if got := screenText(term, false); got != "XBC" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalEraseCharsEdge(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("  ABC\x1b[4G\x1b[10X")
	if got := screenText(term, false); got != "  A" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalEraseCharsWide(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("橋BC\x1b[1G\x1b[1X")
	term.WriteString("X")
	if got := screenText(term, false); got != "X BC" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalEraseCharsPending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE")
	if !term.Cursor().PendingWrap {
		t.Fatal("pending")
	}
	term.WriteString("\x1b[X")
	if term.Cursor().PendingWrap {
		t.Fatal("erase did not clear pending")
	}
	term.WriteString("X")
	if got := screenText(term, false); got != "ABCDX" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalEraseCharsWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE123")
	if !term.HistoryRow(0).Wrapped {
		t.Fatal("row not wrapped")
	}
	term.WriteString("\x1b[1;1H\x1b[1X")
	if term.HistoryRow(0).Wrapped {
		t.Fatal("erase did not clear wrap")
	}
	term.WriteString("X")
	if got := screenText(term, false); got != "XBCDE\n123" {
		t.Fatalf("text = %q", got)
	}
}
