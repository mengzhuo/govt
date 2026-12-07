package govt

import (
	"bytes"
	"strings"
	"testing"
)

func newTest(cols, rows int) *Terminal {
	return New(Options{Cols: cols, Rows: rows, MaxScrollback: 100})
}

func feedTerm(t *Terminal, s string) { _, _ = t.WriteString(s) }

func wantLine(t *testing.T, term *Terminal, y int, want string) {
	t.Helper()
	if got := term.Screen().Line(y); got != want {
		t.Fatalf("line %d = %q, want %q (screen=%q)", y, got, want, term.PlainText())
	}
}

func wantCursor(t *testing.T, term *Terminal, x, y int) {
	t.Helper()
	if c := term.Cursor(); c.X != x || c.Y != y {
		t.Fatalf("cursor = (%d,%d), want (%d,%d)", c.X, c.Y, x, y)
	}
}

func TestBasicPrint(t *testing.T) {
	term := newTest(10, 3)
	feedTerm(term, "hi")
	wantLine(t, term, 0, "hi")
	wantCursor(t, term, 2, 0)
}

func TestWrap(t *testing.T) {
	term := newTest(5, 3)
	feedTerm(term, "abcdef")
	wantLine(t, term, 0, "abcde")
	wantLine(t, term, 1, "f")
	wantCursor(t, term, 1, 1)
	if !term.Screen().RowWrapped(0) {
		t.Fatal("row 0 should be marked wrapped")
	}
}

func TestWideChars(t *testing.T) {
	term := newTest(6, 2)
	feedTerm(term, "你a")
	wantLine(t, term, 0, "你a")
	wantCursor(t, term, 3, 0)
	if c := term.Screen().Cell(0, 0); !c.Wide {
		t.Fatal("expected wide leading cell")
	}
	if c := term.Screen().Cell(1, 0); !c.Cont {
		t.Fatal("expected continuation cell")
	}
}

func TestCombining(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "e\u0301")
	wantLine(t, term, 0, "e\u0301")
	if c := term.Screen().Cell(0, 0); c.CombiningLen() != 1 {
		t.Fatalf("combining = %v", c.CombiningRunes())
	}
}

func TestCursorPosition(t *testing.T) {
	term := newTest(10, 5)
	feedTerm(term, "\x1b[2;3H")
	wantCursor(t, term, 2, 1)
	feedTerm(term, "\x1b[3A")
	wantCursor(t, term, 2, 0)
	feedTerm(term, "\x1b[10C")
	wantCursor(t, term, 9, 0)
}

func TestErase(t *testing.T) {
	term := newTest(6, 3)
	feedTerm(term, "abcdef\r\nghijkl\r\n")
	feedTerm(term, "\x1b[1;3H\x1b[K")
	wantLine(t, term, 0, "ab")
	feedTerm(term, "\x1b[2J")
	wantLine(t, term, 0, "")
	wantLine(t, term, 1, "")
}

func TestInsertDeleteChars(t *testing.T) {
	term := newTest(8, 2)
	feedTerm(term, "abcdef\x1b[1;2H\x1b[2@")
	wantLine(t, term, 0, "a  bcdef")
}

func TestInsertDeleteLines(t *testing.T) {
	term := newTest(4, 4)
	feedTerm(term, "a\r\nb\r\nc\r\nd")
	feedTerm(term, "\x1b[2;1H\x1b[L")
	wantLine(t, term, 0, "a")
	wantLine(t, term, 1, "")
	wantLine(t, term, 2, "b")
	wantLine(t, term, 3, "c")
}

func TestScrollback(t *testing.T) {
	term := newTest(5, 2)
	feedTerm(term, "a\r\nb\r\nc")
	wantLine(t, term, 0, "b")
	wantLine(t, term, 1, "c")
	if got := term.Screen().ScrollbackLen(); got != 1 {
		t.Fatalf("scrollback len = %d, want 1", got)
	}
	if got := term.Screen().ScrollbackLine(0); got != "a" {
		t.Fatalf("scrollback line = %q", got)
	}
}

func TestScrollRegion(t *testing.T) {
	term := newTest(5, 4)
	feedTerm(term, "a\x1b[2;1Hb\x1b[3;1Hc\x1b[4;1Hd")
	// Restrict scrolling to rows 2-3, then scroll at the bottom margin.
	feedTerm(term, "\x1b[2;3r\x1b[3;1H\nX")
	wantLine(t, term, 0, "a")
	wantLine(t, term, 1, "c")
	wantLine(t, term, 2, "X")
	wantLine(t, term, 3, "d")
}

func TestOriginMode(t *testing.T) {
	term := newTest(6, 5)
	feedTerm(term, "\x1b[2;4r\x1b[?6h\x1b[1;1H")
	wantCursor(t, term, 0, 1)
	feedTerm(term, "\x1b[9;9H")
	wantCursor(t, term, 5, 3)
}

func TestAltScreen(t *testing.T) {
	term := newTest(8, 3)
	feedTerm(term, "main")
	feedTerm(term, "\x1b[?1049h")
	if !term.UsingAltScreen() {
		t.Fatal("expected alt screen")
	}
	if got := term.Screen().Line(0); got != "" {
		t.Fatalf("alt screen not cleared: %q", got)
	}
	feedTerm(term, "alt")
	feedTerm(term, "\x1b[?1049l")
	if term.UsingAltScreen() {
		t.Fatal("expected primary screen")
	}
	wantLine(t, term, 0, "main")
}

func TestSGR(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b[1;31;48;5;21mX")
	c := term.Screen().Cell(0, 0)
	if c.Style.Attrs&AttrBold == 0 {
		t.Fatal("expected bold")
	}
	if !c.Style.FG.IsPalette() || c.Style.FG.PaletteIndex() != 1 {
		t.Fatalf("fg = %v", c.Style.FG)
	}
	if !c.Style.BG.IsPalette() || c.Style.BG.PaletteIndex() != 21 {
		t.Fatalf("bg = %v", c.Style.BG)
	}
}

func TestSGRColonColor(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b[38:2::240:143:104mX")
	c := term.Screen().Cell(0, 0)
	r, g, b := c.Style.FG.RGB()
	if r != 240 || g != 143 || b != 104 {
		t.Fatalf("rgb = %d,%d,%d", r, g, b)
	}
}

func TestSGRUnderlineStyle(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b[4:3mX")
	if got := term.Screen().Cell(0, 0).Style.Underline(); got != UnderlineCurly {
		t.Fatalf("underline = %d", got)
	}
}

func TestTabs(t *testing.T) {
	term := newTest(10, 2)
	feedTerm(term, "a\tb")
	wantCursor(t, term, 9, 0)
	feedTerm(term, "\x1b[3g\x1b[1;1H\t")
	wantCursor(t, term, 9, 0)
}

func TestCharset(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b(0q")
	if r := term.Screen().Cell(0, 0).Rune; r != '\u23bc' {
		t.Fatalf("rune = %q", r)
	}
}

func TestDECALN(t *testing.T) {
	term := newTest(3, 2)
	feedTerm(term, "\x1b#8")
	for y := 0; y < 2; y++ {
		if got := term.Screen().Line(y); got != "EEE" {
			t.Fatalf("line %d = %q", y, got)
		}
	}
}

func TestSaveRestore(t *testing.T) {
	term := newTest(6, 3)
	feedTerm(term, "ab\x1b7\x1b[3;1Hcd\x1b8X")
	wantLine(t, term, 0, "abX")
}

func TestTitle(t *testing.T) {
	term := newTest(4, 2)
	var got string
	term.SetCallbacks(Callbacks{Title: func(s string) { got = s }})
	feedTerm(term, "\x1b]2;hello\x07")
	if term.Title() != "hello" || got != "hello" {
		t.Fatalf("title = %q callback = %q", term.Title(), got)
	}
}

func TestHyperlink(t *testing.T) {
	term := newTest(6, 2)
	feedTerm(term, "\x1b]8;id=42;http://example.com\x1b\\x\x1b]8;;\x1b\\")
	c := term.Screen().Cell(0, 0)
	if c.Link == 0 {
		t.Fatal("expected link id")
	}
	if uri := term.HyperlinkURI(c.Link); uri != "http://example.com" {
		t.Fatalf("uri = %q", uri)
	}
}

func TestPaletteOSC(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b]4;1;rgb:ff/00/00\x1b\\")
	r, g, b := term.PaletteColor(1).RGB()
	if r != 255 || g != 0 || b != 0 {
		t.Fatalf("palette 1 = %d,%d,%d", r, g, b)
	}
}

func TestClipboardOSC(t *testing.T) {
	term := newTest(4, 2)
	var sel string
	var data []byte
	term.SetCallbacks(Callbacks{Clipboard: func(s string, d []byte) { sel, data = s, d }})
	feedTerm(term, "\x1b]52;c;aGVsbG8=\x1b\\")
	if sel != "c" || string(data) != "hello" {
		t.Fatalf("clipboard = %q %q", sel, data)
	}
}

func TestDA(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b[c")
	if got := string(term.TakeResponses()); got != "\x1b[?62;22c" {
		t.Fatalf("DA = %q", got)
	}
}

func TestDSR(t *testing.T) {
	term := newTest(6, 3)
	feedTerm(term, "\x1b[2;3H\x1b[6n")
	if got := string(term.TakeResponses()); got != "\x1b[2;3R" {
		t.Fatalf("DSR = %q", got)
	}
}

func TestDECRQM(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b[?25$p")
	if got := string(term.TakeResponses()); got != "\x1b[?25;1$y" {
		t.Fatalf("DECRQM = %q", got)
	}
}

func TestDECRQSS(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b[1m\x1bP$qm\x1b\\")
	if got := string(term.TakeResponses()); !strings.Contains(got, "0;1m") {
		t.Fatalf("DECRQSS = %q", got)
	}
}

func TestResize(t *testing.T) {
	term := newTest(6, 3)
	feedTerm(term, "abc")
	term.Resize(10, 5)
	if cols, rows := term.Size(); cols != 10 || rows != 5 {
		t.Fatalf("size = %d,%d", cols, rows)
	}
	wantLine(t, term, 0, "abc")
	term.Resize(3, 2)
	if got := term.Screen().Line(0); got != "abc" {
		t.Fatalf("after shrink = %q", got)
	}
}

func TestUTF8(t *testing.T) {
	term := newTest(10, 2)
	feedTerm(term, "你好")
	wantLine(t, term, 0, "你好")
	wantCursor(t, term, 4, 0)
}

func TestInsertMode(t *testing.T) {
	term := newTest(6, 2)
	feedTerm(term, "abc\x1b[4h\x1b[1;1HX")
	wantLine(t, term, 0, "Xabc")
}

func TestNewlineMode(t *testing.T) {
	term := newTest(6, 3)
	feedTerm(term, "\x1b[20ha\nb")
	wantLine(t, term, 0, "a")
	wantLine(t, term, 1, "b")
	wantCursor(t, term, 1, 1)
}

func TestREP(t *testing.T) {
	term := newTest(6, 2)
	feedTerm(term, "x\x1b[3b")
	wantLine(t, term, 0, "xxxx")
}

func TestSoftReset(t *testing.T) {
	term := newTest(6, 3)
	feedTerm(term, "\x1b[1m\x1b[?6h\x1b[!p")
	if term.Screen().pen.Attrs&AttrBold != 0 {
		t.Fatal("bold should be reset")
	}
	if term.decMode(6) {
		t.Fatal("origin mode should be reset")
	}
}

func TestResponseWriter(t *testing.T) {
	var buf bytes.Buffer
	term := New(Options{Cols: 4, Rows: 2, ResponseWriter: &buf})
	feedTerm(term, "\x1b[c")
	if buf.String() != "\x1b[?62;22c" {
		t.Fatalf("writer = %q", buf.String())
	}
	if term.TakeResponses() != nil {
		t.Fatal("responses should go to the writer")
	}
}
