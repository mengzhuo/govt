package govt

import (
	"strings"
	"testing"
)

func TestWideEraseBoundary(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "你")
	feedTerm(term, "\x1b[1;2H\x1b[K")
	wantLine(t, term, 0, "")
	if c := term.Screen().Cell(0, 0); c.Rune != 0 || c.Cont {
		t.Fatalf("orphan wide cell: %+v", c)
	}
}

func TestWideDeleteRepair(t *testing.T) {
	term := newTest(6, 2)
	feedTerm(term, "a你b")
	feedTerm(term, "\x1b[1;2H\x1b[P")
	scr := term.Screen()
	for x := 0; x < 6; x++ {
		c := scr.Cell(x, 0)
		if c.Cont && (x == 0 || !scr.Cell(x-1, 0).Wide) {
			t.Fatalf("orphan continuation at %d", x)
		}
		if c.Wide && (x+1 >= 6 || !scr.Cell(x+1, 0).Cont) {
			t.Fatalf("orphan wide at %d", x)
		}
	}
}

func TestReverseIndexScroll(t *testing.T) {
	term := newTest(5, 3)
	feedTerm(term, "a\x1b[2;1Hb\x1b[3;1Hc")
	feedTerm(term, "\x1b[1;1H\x1bM")
	wantLine(t, term, 0, "")
	wantLine(t, term, 1, "a")
	wantLine(t, term, 2, "b")
}

func TestScrollbackLimit(t *testing.T) {
	term := New(Options{Cols: 4, Rows: 2, MaxScrollback: 3})
	feedTerm(term, "a\r\nb\r\nc\r\nd\r\ne\r\nf")
	if got := term.Screen().ScrollbackLen(); got != 3 {
		t.Fatalf("scrollback len = %d", got)
	}
	want := []string{"b", "c", "d"}
	for i, w := range want {
		if got := term.Screen().ScrollbackLine(i); got != w {
			t.Fatalf("scrollback[%d] = %q, want %q", i, got, w)
		}
	}
}

func TestAltScrollbackIsolation(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "a\r\nb\r\nc")
	before := term.Screen().ScrollbackLen()
	feedTerm(term, "\x1b[?1049h")
	for i := 0; i < 10; i++ {
		feedTerm(term, "x\r\n")
	}
	feedTerm(term, "\x1b[?1049l")
	if got := term.Screen().ScrollbackLen(); got != before {
		t.Fatalf("primary scrollback changed: %d -> %d", before, got)
	}
}

func TestAltScreenCursorRestore(t *testing.T) {
	term := newTest(8, 4)
	feedTerm(term, "\x1b[2;3H")
	feedTerm(term, "\x1b[?1049h\x1b[1;1Hx")
	feedTerm(term, "\x1b[?1049l")
	wantCursor(t, term, 2, 1)
}

func TestAltScreen47Preserves(t *testing.T) {
	term := newTest(6, 2)
	feedTerm(term, "main\x1b[?47h\x1b[Halt")
	feedTerm(term, "\x1b[?47l")
	wantLine(t, term, 0, "main")
	feedTerm(term, "\x1b[?47h")
	wantLine(t, term, 0, "alt")
}

func TestMode1048(t *testing.T) {
	term := newTest(6, 3)
	feedTerm(term, "\x1b[2;2H\x1b[?1048h\x1b[3;3H\x1b[?1048l")
	wantCursor(t, term, 1, 1)
}

func TestRIS(t *testing.T) {
	term := newTest(6, 3)
	feedTerm(term, "hello\x1b[1;1H\x1b[?6h\x1b[4h\x1b[31m")
	feedTerm(term, "\x1bc")
	wantLine(t, term, 0, "")
	if term.DECMode(6) || term.ANSIMode(4) || term.Screen().pen.FG != ColorDefault {
		t.Fatalf("reset incomplete: %+v", term.Screen().pen)
	}
}

func TestCursorHidden(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b[?25l")
	if term.Cursor().Visible {
		t.Fatal("cursor should be hidden")
	}
	feedTerm(term, "\x1b[?25h")
	if !term.Cursor().Visible {
		t.Fatal("cursor should be visible")
	}
}

func TestCursorStyle(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b[4 q")
	c := term.Cursor()
	if c.Style != CursorUnderline || c.Blink {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestMouseAndPasteModes(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b[?1000h")
	if term.MouseTracking() != MouseTrackingButton {
		t.Fatalf("mouse = %d", term.MouseTracking())
	}
	feedTerm(term, "\x1b[?1003h")
	if term.MouseTracking() != MouseTrackingAny {
		t.Fatalf("mouse = %d", term.MouseTracking())
	}
	feedTerm(term, "\x1b[?1003l\x1b[?1000l")
	feedTerm(term, "\x1b[?2004h")
	if !term.BracketedPaste() {
		t.Fatal("bracketed paste should be on")
	}
}

func TestOSCColors(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b]10;rgb:11/22/33\x1b\\")
	r, g, b := term.DefaultForeground().RGB()
	if r != 0x11 || g != 0x22 || b != 0x33 {
		t.Fatalf("fg = %d,%d,%d", r, g, b)
	}
	feedTerm(term, "\x1b]10;?\x1b\\")
	if got := string(term.TakeResponses()); !strings.Contains(got, "rgb:1111/2222/3333") {
		t.Fatalf("query = %q", got)
	}
	feedTerm(term, "\x1b]110\x1b\\")
	if r, g, _ := term.DefaultForeground().RGB(); r == 0x11 && g == 0x22 {
		t.Fatal("110 should reset fg")
	}
}

func TestOSCPaletteQuery(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b]4;1;rgb:ff/00/00\x1b\\")
	feedTerm(term, "\x1b]4;1;?\x1b\\")
	if got := string(term.TakeResponses()); got != "\x1b]4;1;rgb:ffff/0000/0000\x1b\\" {
		t.Fatalf("response = %q", got)
	}
	feedTerm(term, "\x1b]104;1\x1b\\")
	if r, _, _ := term.PaletteColor(1).RGB(); r == 0xff {
		t.Fatal("104 should reset palette 1")
	}
}

func TestOSCClipboardQuery(t *testing.T) {
	term := newTest(4, 2)
	term.SetCallbacks(Callbacks{ClipboardQuery: func(sel string) ([]byte, bool) {
		return []byte("hi"), true
	}})
	feedTerm(term, "\x1b]52;c;?\x1b\\")
	if got := string(term.TakeResponses()); got != "\x1b]52;c;aGk=\x1b\\" {
		t.Fatalf("response = %q", got)
	}
}

func TestOSCPwd(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b]7;file:///home/me/project\x1b\\")
	if term.Pwd() != "/home/me/project" {
		t.Fatalf("pwd = %q", term.Pwd())
	}
}

func TestIconTitle(t *testing.T) {
	term := newTest(4, 2)
	var title, icon string
	term.SetCallbacks(Callbacks{
		Title:     func(s string) { title = s },
		IconTitle: func(s string) { icon = s },
	})
	feedTerm(term, "\x1b]1;icon-only\x07")
	if icon != "icon-only" || title != "" {
		t.Fatalf("title=%q icon=%q", title, icon)
	}
}

func TestDECRQMANSIMode(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b[4h\x1b[4$p")
	if got := string(term.TakeResponses()); got != "\x1b[4;1$y" {
		t.Fatalf("response = %q", got)
	}
}

func TestDECRQSSRegion(t *testing.T) {
	term := newTest(4, 4)
	feedTerm(term, "\x1b[2;3r\x1bP$qr\x1b\\")
	if got := string(term.TakeResponses()); got != "\x1bP1$r2;3r\x1b\\" {
		t.Fatalf("response = %q", got)
	}
}

func TestDECSTBM(t *testing.T) {
	term := newTest(4, 4)
	feedTerm(term, "\x1b[2;3H\x1b[2;3r")
	wantCursor(t, term, 0, 0)
	if top, bottom, _, _ := term.Screen().Margins(); top != 1 || bottom != 2 {
		t.Fatalf("margins = %d,%d", top, bottom)
	}
}

func TestLeftRightMargins(t *testing.T) {
	term := newTest(10, 3)
	feedTerm(term, "\x1b[?69h\x1b[2;4s")
	_, _, left, right := term.Screen().Margins()
	if left != 1 || right != 3 {
		t.Fatalf("margins = %d,%d", left, right)
	}
	feedTerm(term, "\x1b[2;2H\x1b[99C")
	wantCursor(t, term, 3, 1)
}

func TestXTVERSION(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b[>0q")
	if got := string(term.TakeResponses()); !strings.Contains(got, "govt") {
		t.Fatalf("response = %q", got)
	}
}

func TestXTGETTCAP(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1bP+q544e\x1b\\")
	if got := string(term.TakeResponses()); !strings.Contains(got, "676F7674") {
		t.Fatalf("response = %q", got)
	}
}

func TestC1OSC(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x9d2;c1title\x07")
	if term.Title() != "c1title" {
		t.Fatalf("title = %q", term.Title())
	}
}

func TestHistory(t *testing.T) {
	term := newTest(3, 2)
	feedTerm(term, "a\r\nb\r\nc")
	scr := term.Screen()
	if scr.HistoryLen() != 3 {
		t.Fatalf("history len = %d", scr.HistoryLen())
	}
	if got := scr.HistoryLine(0); got != "a" {
		t.Fatalf("history[0] = %q", got)
	}
	if got := scr.HistoryLine(2); got != "c" {
		t.Fatalf("history[2] = %q", got)
	}
}
