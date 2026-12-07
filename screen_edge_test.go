package govt

import "testing"

func TestEraseDisplayModes(t *testing.T) {
	term := newTest(3, 3)
	feedTerm(term, "aaa\x1b[2;1Hbbb\x1b[3;1Hccc")
	feedTerm(term, "\x1b[2;2H\x1b[1J")
	wantLine(t, term, 0, "")
	wantLine(t, term, 1, "  b")
	wantLine(t, term, 2, "ccc")

	feedTerm(term, "\x1b[2J")
	wantLine(t, term, 0, "")
	wantLine(t, term, 2, "")

	feedTerm(term, "\x1b[9J\x1b[9K")
}

func TestEraseLineModes(t *testing.T) {
	term := newTest(3, 2)
	feedTerm(term, "abc\x1b[1;2H\x1b[1K")
	wantLine(t, term, 0, "  c")
	feedTerm(term, "\x1b[2K")
	wantLine(t, term, 0, "")
}

func TestEraseDisplayClearsScrollback(t *testing.T) {
	term := newTest(3, 1)
	feedTerm(term, "a\r\nb\r\nc")
	if term.ScrollbackLen() == 0 {
		t.Fatal("expected scrollback")
	}
	feedTerm(term, "\x1b[3J")
	if term.ScrollbackLen() != 0 {
		t.Fatal("3J did not clear scrollback")
	}
}

func TestClearWideAtBranches(t *testing.T) {
	term := newTest(6, 1)
	feedTerm(term, "你")
	scr := term.Screen()
	scr.setCursor(1, 0)
	feedTerm(term, "\x1b[K")
	if scr.Cell(0, 0).Rune != 0 || scr.Cell(1, 0).Rune != 0 {
		t.Fatal("EL did not clear both halves of wide char")
	}

	term = newTest(6, 1)
	feedTerm(term, "你")
	scr = term.Screen()
	scr.setCursor(1, 0)
	feedTerm(term, "x")
	if scr.Cell(0, 0).Rune != 0 || scr.Cell(1, 0).Rune != 'x' {
		t.Fatalf("overwrite continuation: %q %q", scr.Cell(0, 0).Rune, scr.Cell(1, 0).Rune)
	}

	term = newTest(6, 1)
	feedTerm(term, "你")
	scr = term.Screen()
	scr.setCursor(0, 0)
	feedTerm(term, "y")
	if scr.Cell(0, 0).Rune != 'y' || scr.Cell(1, 0).Rune != 0 {
		t.Fatalf("overwrite lead: %q %q", scr.Cell(0, 0).Rune, scr.Cell(1, 0).Rune)
	}
}

func TestLastCellPtrBranches(t *testing.T) {
	term := newTest(3, 2)
	feedTerm(term, "abc")
	if c := term.Screen().lastCellPtr(); c == nil || c.Rune != 'c' {
		t.Fatal("pending wrap cell")
	}

	term = newTest(3, 2)
	feedTerm(term, "abcd")
	scr := term.Screen()
	scr.setCursor(0, 1)
	if c := scr.lastCellPtr(); c == nil || c.Rune != 'c' {
		t.Fatalf("previous wrapped cell = %+v", c)
	}

	term = newTest(6, 1)
	feedTerm(term, "你")
	scr = term.Screen()
	scr.setCursor(1, 0)
	if c := scr.lastCellPtr(); c == nil || c.Rune != '你' {
		t.Fatal("continuation cell")
	}
}

func TestCursorClampAndRestore(t *testing.T) {
	term := newTest(4, 2)
	scr := term.Screen()
	scr.cursor.X, scr.cursor.Y = -5, 99
	scr.clampCursor()
	if scr.cursor.X != 0 || scr.cursor.Y != 1 {
		t.Fatalf("clamp = %d,%d", scr.cursor.X, scr.cursor.Y)
	}
	scr.cursor.X, scr.cursor.Y = 99, -5
	scr.clampCursor()
	if scr.cursor.X != 3 || scr.cursor.Y != 0 {
		t.Fatalf("clamp = %d,%d", scr.cursor.X, scr.cursor.Y)
	}
	if _, ok := scr.restoreCursor(); ok {
		t.Fatal("restore without save")
	}
}

func TestMarginsInvalid(t *testing.T) {
	term := newTest(5, 4)
	scr := term.Screen()
	if scr.setMargins(2, 2) || scr.setMargins(3, 1) {
		t.Fatal("invalid vertical margins accepted")
	}
	if scr.setLeftRightMargins(3, 3) || scr.setLeftRightMargins(4, 2) {
		t.Fatal("invalid horizontal margins accepted")
	}
	scr.setCharset(-1, CharsetUK)
	scr.setCharset(4, CharsetUK)
	scr.selectGL(-1)
	scr.selectGL(4)
	scr.singleShift(9)
	scr.clearCells(99, 0, 1, Style{})
	scr.clearCells(0, -5, 99, Style{})
	scr.normalizeRow(-1)
	scr.normalizeRow(99)
}

func TestScrollDownRegion(t *testing.T) {
	term := newTest(3, 4)
	feedTerm(term, "a\x1b[2;1Hb\x1b[3;1Hc\x1b[4;1Hd")
	feedTerm(term, "\x1b[2;3r\x1b[1T")
	wantLine(t, term, 0, "a")
	wantLine(t, term, 1, "")
	wantLine(t, term, 2, "b")
	wantLine(t, term, 3, "d")
}

func TestResizeRowsOnly(t *testing.T) {
	term := newTest(5, 4)
	feedTerm(term, "\x1b[4;1Hz")
	term.Resize(5, 2)
	wantLine(t, term, 1, "z")
	wantCursor(t, term, 1, 1)

	term.Resize(5, 4)
	wantLine(t, term, 3, "z")
}

func TestReflowEmptyAndPending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.Resize(3, 2)
	wantCursor(t, term, 0, 0)
	if got := term.Screen().Line(0); got != "" {
		t.Fatalf("line = %q", got)
	}

	term = New(Options{Cols: 3, Rows: 2})
	feedTerm(term, "abc")
	term.Resize(4, 2)
	wantLine(t, term, 0, "abc")
}

func TestReflowPendingAndTopHalf(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 2, MaxScrollback: 10})
	feedTerm(term, "abcdef")
	feedTerm(term, "\r\n")
	term.Resize(5, 2)
	wantLine(t, term, 0, "f")
}

func TestPushScrollbackDisabled(t *testing.T) {
	s := newScreen(2, 1, 0)
	s.pushScrollback(Row{Cells: make([]Cell, 2)})
	if s.scrollback.Len() != 0 {
		t.Fatal("scrollback should be disabled")
	}
}

func TestWideAtEdges(t *testing.T) {
	term := New(Options{Cols: 1, Rows: 1})
	feedTerm(term, "你")
	if got := term.Screen().Line(0); got != "" {
		t.Fatalf("one-column wide = %q", got)
	}

	term = New(Options{Cols: 3, Rows: 1})
	feedTerm(term, "\x1b[?7lab你")
	if !term.Screen().Cell(1, 0).Wide {
		t.Fatalf("wide cell not placed: %q", term.Screen().Line(0))
	}
}
