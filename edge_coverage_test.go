package govt

import (
	"strings"
	"testing"
)

func TestAdditionalCoreAPI(t *testing.T) {
	term := New(Options{Cols: 0, Rows: 0, MaxScrollback: -1})
	if cols, rows := term.Size(); cols != 80 || rows != 24 {
		t.Fatalf("default size = %dx%d", cols, rows)
	}
	if n, err := term.Write(nil); n != 0 || err != nil {
		t.Fatalf("empty write = %d %v", n, err)
	}
	term.PrintASCII(nil)
	if n, err := term.WriteString(""); n != 0 || err != nil {
		t.Fatalf("empty string write = %d %v", n, err)
	}

	term.WriteString("\x1b_apc-data\x1b\\")
	if style, blink := term.DefaultCursorStyle(); style != CursorBlock || !blink {
		t.Fatalf("default cursor = %v %v", style, blink)
	}
	term.SetDefaultCursor(CursorUnderline, true)
	if style, blink := term.DefaultCursorStyle(); style != CursorUnderline || !blink {
		t.Fatalf("configured cursor = %v %v", style, blink)
	}
	term.Reset()
	if c := term.Cursor(); c.Style != CursorUnderline || !c.Blink {
		t.Fatalf("reset cursor = %+v", c)
	}

	rv := RowView{Cells: []Cell{{Rune: 'a'}}}
	if rv.Cell(0).Rune != 'a' || rv.Cell(-1).Rune != 0 || rv.Cell(1).Rune != 0 {
		t.Fatal("RowView.Cell")
	}

	term2 := New(Options{Cols: 4, Rows: 2, MaxScrollback: 4})
	term2.WriteString("e\u0301")
	row := findHistoryRow(t, term2, "e\u0301")
	hc := term2.HistoryCell(row, 0)
	if hc.CombiningLen() != 1 {
		t.Fatalf("combining = %#v", hc.CombiningRunes())
	}
	hc.SetCombiningAt(0, 'x')
	if got := term2.HistoryCell(row, 0).CombiningAt(0); got != '\u0301' {
		t.Fatal("HistoryCell combining is not copied")
	}
	hr := term2.HistoryRow(row)
	hr.Cells[0].SetCombiningAt(0, 'y')
	if got := term2.HistoryRow(row).Cells[0].CombiningAt(0); got != '\u0301' {
		t.Fatal("HistoryRow combining is not copied")
	}
	if term2.HistoryCell(-1, 0).Rune != 0 || term2.HistoryCell(0, -1).Rune != 0 || term2.HistoryCell(0, 99).Rune != 0 {
		t.Fatal("invalid HistoryCell accepted")
	}
	if term2.Screen().HistoryRowID(-1) != 0 || term2.Screen().HistoryRowID(99) != 0 || term2.Screen().RowID(0) != term2.RowID(0) {
		t.Fatal("row ID aliases")
	}
	if term2.TopHistoryRow() < 0 {
		t.Fatal("negative top")
	}
	term2.ScrollToRow(9999)
	if !term2.AtBottom() {
		t.Fatal("scroll to far row")
	}
	term2.ScrollToRow(-9999)
	term2.ScrollBy(-9999)
	if !term2.AtBottom() {
		t.Fatal("scroll clamp")
	}
	term2.Resize(0, 0)
	if cols, rows := term2.Size(); cols < 1 || rows < 1 {
		t.Fatalf("resize clamp = %dx%d", cols, rows)
	}
}

func TestWriteWhileScrolledAdjustsViewport(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 2, MaxScrollback: 20})
	for i := 0; i < 8; i++ {
		term.WriteString(strings.Repeat("x", 5) + "\r\n")
	}
	term.ScrollBy(2)
	term.WriteString("newline\r\n")
	if term.AtBottom() {
		t.Fatal("viewport unexpectedly at bottom")
	}
	term.ScrollBy(-100)
	if !term.AtBottom() {
		t.Fatal("viewport did not clamp")
	}
}

func TestEditingAndAPCCoverage(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 4})
	term.WriteString("abcdef\r\nghijkl\r\nmnopqr\r\nstuvwx")
	feedTerm(term, "\x1b[2;2H\x1b[1J")
	feedTerm(term, "\x1b[2J")
	feedTerm(term, "\x1b[3J")
	feedTerm(term, "\x1b[999X")
	feedTerm(term, "\x1b[999P")
	feedTerm(term, "\x1b[999@")
	feedTerm(term, "\x1b[999L")
	feedTerm(term, "\x1b[999M")
	term.Execute(0x00)
	term.APCStart()
	term.APCData(1)
	term.APCEnd()

	term2 := New(Options{Cols: 10, Rows: 4})
	term2.WriteString("alt-screen")
	feedTerm(term2, "\x1b[?1049h\x1b[?1049h")
	feedTerm(term2, "\x1b[?1049l")
	if term2.Screen() == nil {
		t.Fatal("screen lost")
	}
}

func TestCoverageHelperBranches(t *testing.T) {
	if got := scanASCII(nil, 0); got != 0 {
		t.Fatalf("scanASCII empty = %d", got)
	}
	b := []byte("abc\x1b")
	if got := scanASCII(&b[0], len(b)); got != 3 {
		t.Fatalf("scanASCII = %d", got)
	}
	fillCellStyle(nil, Style{})
	cells := make([]Cell, 3)
	cells[0].Rune = 'x'
	fillCellStyle(cells, Style{})
	for i, c := range cells {
		if c.Rune != 0 {
			t.Fatalf("zero fill %d = %+v", i, c)
		}
	}

	s := New(Options{Cols: 4, Rows: 2}).Screen()
	s.recycle(make([]Cell, 1))
	s.recycle(nil)
	for i := 0; i < s.rows+2; i++ {
		s.recycle(make([]Cell, s.cols))
	}
}

func TestKeyboardProtocolModes(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 2})
	feedTerm(term, "\x1b[>1u")
	if got := term.ModeState().KittyKeyboard; got != 1 {
		t.Fatalf("kitty flags = %d", got)
	}
	feedTerm(term, "\x1b[=4;2u")
	if got := term.ModeState().KittyKeyboard; got != 5 {
		t.Fatalf("kitty OR = %d", got)
	}
	feedTerm(term, "\x1b[=1;3u")
	if got := term.ModeState().KittyKeyboard; got != 4 {
		t.Fatalf("kitty remove = %d", got)
	}
	term.TakeResponses()
	feedTerm(term, "\x1b[?u")
	if got := string(term.TakeResponses()); got != "\x1b[?4u" {
		t.Fatalf("kitty query = %q", got)
	}
	feedTerm(term, "\x1b[>4;2m")
	if got := term.ModeState().ModifyOtherKeys; got != 2 {
		t.Fatalf("modifyOtherKeys = %d", got)
	}
	term.TakeResponses()
	feedTerm(term, "\x1b[?4m")
	if got := string(term.TakeResponses()); got != "\x1b[>4;2m" {
		t.Fatalf("modifyOtherKeys query = %q", got)
	}
	term.Reset()
	if term.ModeState().KittyKeyboard != 0 || term.ModeState().ModifyOtherKeys != 0 {
		t.Fatalf("reset keyboard modes = %+v", term.ModeState())
	}
}
