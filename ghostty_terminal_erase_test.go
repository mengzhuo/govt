package govt

import "testing"

func TestGhosttyTerminalEraseCharsSimple(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\x1b[1G\x1b[2X")
	term.WriteString("X")
	if got := ghosttyScreenText(term, false); got != "X C" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalEraseCharsMin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\x1b[1G\x1b[0X")
	term.WriteString("X")
	if got := ghosttyScreenText(term, false); got != "XBC" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalEraseCharsEdge(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("  ABC\x1b[4G\x1b[10X")
	if got := ghosttyScreenText(term, false); got != "  A" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalEraseCharsWide(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("橋BC\x1b[1G\x1b[1X")
	term.WriteString("X")
	if got := ghosttyScreenText(term, false); got != "X BC" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalEraseCharsPending(t *testing.T) {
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
	if got := ghosttyScreenText(term, false); got != "ABCDX" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalEraseCharsWrap(t *testing.T) {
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
	if got := ghosttyScreenText(term, false); got != "XBCDE\n123" {
		t.Fatalf("text = %q", got)
	}
}
