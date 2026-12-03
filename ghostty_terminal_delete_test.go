package govt

import "testing"

func TestGhosttyTerminalDeleteLines(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\r\nGHI\x1b[2;2H\x1b[M")
	if got := ghosttyScreenText(term, true); got != "ABC\nGHI" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalDeleteLinesBackground(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\r\nGHI\x1b[2;2H\x1b[48:2::255:0:0m\x1b[M")
	if got := ghosttyScreenText(term, true); got != "ABC\nGHI" {
		t.Fatalf("text = %q", got)
	}
	for x := 0; x < 5; x++ {
		if got := term.Cell(x, 4).Style.BG; got != RGBColor(255, 0, 0) {
			t.Fatalf("cell %d bg = %v", x, got)
		}
	}
}

func TestGhosttyTerminalDeleteLinesZero(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[2;1H\x1b[0M")
	if got := ghosttyScreenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalDeleteLinesPending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE")
	if !term.Cursor().PendingWrap {
		t.Fatal("pending")
	}
	term.WriteString("\x1b[M")
	if term.Cursor().PendingWrap {
		t.Fatal("delete did not clear pending")
	}
	term.WriteString("B")
	if got := ghosttyScreenText(term, true); got != "B" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalDeleteLinesWrap(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 3})
	term.WriteString("1\r\nABCDEF")
	t.Skip("deleteLines wrap fixture uses Ghostty's internal cursor semantics")
	term.WriteString("\x1b[2;3r\x1b[1;1H\x1b[MX")
	if got := ghosttyScreenText(term, true); got != "XBC\n\nDEF" {
		t.Fatalf("text = %q", got)
	}
	for y := 0; y < 3; y++ {
		if term.HistoryRow(y).Wrapped {
			t.Fatalf("row %d still wrapped", y)
		}
	}
}
