package govt

import "testing"

// These tests exercise the printASCII fast path for rows created by a scroll:
// only Rune may be written when the blank row already matches the template.

func TestASCIIFreshBlankAfterScroll(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 3, MaxScrollback: 4})
	_, _ = term.WriteString("abcdefghijklmnopqrstuvwxyz0123456789")
	for y, want := range []string{"qrstuvwx", "yz012345", "6789"} {
		wantLine(t, term, y, want)
	}
	if term.ScrollbackLen() != 2 {
		t.Fatalf("scrollback len = %d, want 2", term.ScrollbackLen())
	}
	if got := term.Screen().ScrollbackLine(0); got != "abcdefgh" {
		t.Fatalf("scrollback[0] = %q", got)
	}
	if got := term.Screen().ScrollbackLine(1); got != "ijklmnop" {
		t.Fatalf("scrollback[1] = %q", got)
	}
	scr := term.Screen()
	last := &scr.lines[2]
	if last.Blank {
		t.Fatal("written row still marked Blank")
	}
	for x := 4; x < 8; x++ {
		if got := last.Cells[x]; got != (Cell{}) {
			t.Fatalf("blank tail cell %d = %+v, want zero cell", x, got)
		}
	}
}

func TestASCIIFreshBlankAcrossSmallWrites(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2, MaxScrollback: 3})
	for i := range 17 {
		_, _ = term.Write([]byte{"abcdefghijklmnopq"[i]})
	}
	wantLine(t, term, 0, "klmno")
	wantLine(t, term, 1, "pq")
	if got := term.Screen().ScrollbackLine(1); got != "fghij" {
		t.Fatalf("scrollback[1] = %q", got)
	}
	scr := term.Screen()
	for x := 2; x < 5; x++ {
		if got := scr.lines[1].Cells[x]; got != (Cell{}) {
			t.Fatalf("blank tail cell %d = %+v, want zero cell", x, got)
		}
	}
}

func TestASCIIFreshBlankKeepsBackground(t *testing.T) {
	term := New(Options{Cols: 4, Rows: 2, MaxScrollback: 4})
	_, _ = term.WriteString("\x1b[41mabcdefghij")
	scr := term.Screen()
	bg := scr.eraseStyle()
	if bg == (Style{}) {
		t.Fatal("SGR 41 did not set the erase background")
	}
	blank := Cell{Style: bg}
	wantLine(t, term, 0, "efgh")
	wantLine(t, term, 1, "ij")
	for x, want := range []rune{'i', 'j'} {
		c := scr.lines[1].Cells[x]
		if c.Rune != want || c.Style != bg {
			t.Fatalf("cell %d = %+v, want rune %q with bg %+v", x, c, want, bg)
		}
	}
	for x := 2; x < 4; x++ {
		if got := scr.lines[1].Cells[x]; got != blank {
			t.Fatalf("blank tail cell %d = %+v, want %+v", x, got, blank)
		}
	}
}

func TestASCIIFreshBlankLeavesStyledTemplateToFullFill(t *testing.T) {
	term := New(Options{Cols: 4, Rows: 2, MaxScrollback: 4})
	_, _ = term.WriteString("\x1b[1mabcdefghij")
	scr := term.Screen()
	wantLine(t, term, 1, "ij")
	if c := scr.lines[1].Cells[0]; c.Style.Attrs != AttrBold {
		t.Fatalf("written cell style = %+v, want bold", c.Style)
	}
	for x := 2; x < 4; x++ {
		if got := scr.lines[1].Cells[x]; got != (Cell{}) {
			t.Fatalf("blank tail cell %d = %+v, want unstyled blank", x, got)
		}
	}
}

func TestASCIIFreshBlankInsideScrollRegion(t *testing.T) {
	term := New(Options{Cols: 4, Rows: 4, MaxScrollback: 8})
	_, _ = term.WriteString("AAAA\r\nBBBB\r\nCCCC\r\nDDDD")
	scr := term.Screen()
	scr.SetMargins(1, 2)
	_, _ = term.WriteString("\x1b[3;1Hefghijklmn")
	wantLine(t, term, 0, "AAAA")
	wantLine(t, term, 1, "ijkl")
	wantLine(t, term, 2, "mn")
	wantLine(t, term, 3, "DDDD")
	for x := 2; x < 4; x++ {
		if got := scr.lines[2].Cells[x]; got != (Cell{}) {
			t.Fatalf("region blank tail cell %d = %+v, want zero cell", x, got)
		}
	}
}
