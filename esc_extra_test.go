package govt

import "testing"

func TestESCCharsetsAndShifts(t *testing.T) {
	term := newTest(10, 2)
	feedTerm(term, "\x1b(0q")
	if r := term.Cell(0, 0).Rune; r != '\u23bc' {
		t.Fatalf("G0 DEC = %q", r)
	}
	feedTerm(term, "\x1b(A#")
	if r := term.Cell(1, 0).Rune; r != '£' {
		t.Fatalf("G0 UK = %q", r)
	}

	term = newTest(10, 2)
	feedTerm(term, "\x1b)0\x0eq")
	if r := term.Cell(0, 0).Rune; r != '\u23bc' {
		t.Fatalf("SO/G1 = %q", r)
	}
	feedTerm(term, "\x0fq")
	if r := term.Cell(1, 0).Rune; r != 'q' {
		t.Fatalf("SI/G0 = %q", r)
	}

	term = newTest(10, 2)
	feedTerm(term, "\x1b*0\x1bNq")
	if r := term.Cell(0, 0).Rune; r != '\u23bc' {
		t.Fatalf("SS2 = %q", r)
	}
	feedTerm(term, "\x1b+0\x1bOq")
	if r := term.Cell(1, 0).Rune; r != '\u23bc' {
		t.Fatalf("SS3 = %q", r)
	}
}

func TestESCSelectGL(t *testing.T) {
	term := newTest(10, 2)
	feedTerm(term, "\x1b*0\x1b}q")
	if r := term.Cell(0, 0).Rune; r != '\u23bc' {
		t.Fatalf("LS2R = %q", r)
	}
	feedTerm(term, "\x1b+0\x1boq")
	if r := term.Cell(1, 0).Rune; r != '\u23bc' {
		t.Fatalf("LS3 = %q", r)
	}
	feedTerm(term, "\x1b|q")
	if r := term.Cell(2, 0).Rune; r != '\u23bc' {
		t.Fatalf("LS3R = %q", r)
	}
	feedTerm(term, "\x1b)B\x1b~q")
	if r := term.Cell(3, 0).Rune; r != 'q' {
		t.Fatalf("LS1R = %q", r)
	}
}

func TestESCFunctions(t *testing.T) {
	term := newTest(6, 4)
	feedTerm(term, "a\x1bD")
	wantCursor(t, term, 1, 1)
	feedTerm(term, "\x1bE")
	wantCursor(t, term, 0, 2)
	feedTerm(term, "\x1bM")
	wantCursor(t, term, 0, 1)
	feedTerm(term, "\x1b[4;1H\x1bM")
	wantCursor(t, term, 0, 2)

	feedTerm(term, "\x1b[1;1H\x1bH\x1b[1;9H\x1bD")
	wantCursor(t, term, 5, 1)
	feedTerm(term, "\x1b[1;1H\t")
	wantCursor(t, term, 5, 0)
}

func TestESCKeypadAndDA(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b=")
	if !term.ApplicationKeypad() {
		t.Fatal("DECKPAM")
	}
	feedTerm(term, "\x1b>")
	if term.ApplicationKeypad() {
		t.Fatal("DECKPNM")
	}
	feedTerm(term, "\x1bZ")
	if got := string(term.TakeResponses()); got != "\x1b[?62;22c" {
		t.Fatalf("DA1 = %q", got)
	}
}

func TestESCResetAndAlign(t *testing.T) {
	term := newTest(3, 2)
	feedTerm(term, "hi\x1b#8")
	wantLine(t, term, 0, "EEE")
	feedTerm(term, "\x1b#5\x1b#3\x1b#4\x1b#6\x1b%G\x1b\\")
	feedTerm(term, "\x1bc")
	wantLine(t, term, 0, "")
}

func TestC1Controls(t *testing.T) {
	term := newTest(6, 3)
	feedTerm(term, "a\x84")
	wantCursor(t, term, 1, 1)
	feedTerm(term, "\x85")
	wantCursor(t, term, 0, 2)
	feedTerm(term, "\x8d")
	wantCursor(t, term, 0, 1)
	feedTerm(term, "\x1b[1;8H\x88\x1b[1;1H\t")
	wantCursor(t, term, 5, 0)
}

func TestControlChars(t *testing.T) {
	term := newTest(6, 3)
	feedTerm(term, "a\x0b\rb\x0c\rc")
	wantLine(t, term, 0, "a")
	wantLine(t, term, 1, "b")
	wantLine(t, term, 2, "c")
	feedTerm(term, "\x1b[1;1H\x08X")
	wantLine(t, term, 0, "X")
}
