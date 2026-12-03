package govt

import (
	"fmt"
	"strings"
	"testing"
)

func TestCSIEditingOps(t *testing.T) {
	t.Run("ech", func(t *testing.T) {
		term := newTest(6, 2)
		feedTerm(term, "abcdef\x1b[1;3H\x1b[2X")
		wantLine(t, term, 0, "ab  ef")
	})
	t.Run("ich", func(t *testing.T) {
		term := newTest(6, 2)
		feedTerm(term, "abcdef\x1b[1;1H\x1b[2@")
		wantLine(t, term, 0, "  abcd")
	})
	t.Run("dch", func(t *testing.T) {
		term := newTest(6, 2)
		feedTerm(term, "abcdef\x1b[1;1H\x1b[2P")
		wantLine(t, term, 0, "cdef")
	})
	t.Run("il", func(t *testing.T) {
		term := newTest(3, 4)
		feedTerm(term, "a\x1b[2;1Hb\x1b[3;1Hc\x1b[4;1Hd")
		feedTerm(term, "\x1b[2;1H\x1b[L")
		wantLine(t, term, 0, "a")
		wantLine(t, term, 1, "")
		wantLine(t, term, 2, "b")
		wantLine(t, term, 3, "c")
	})
	t.Run("dl", func(t *testing.T) {
		term := newTest(3, 4)
		feedTerm(term, "a\x1b[2;1Hb\x1b[3;1Hc\x1b[4;1Hd")
		feedTerm(term, "\x1b[2;1H\x1b[M")
		wantLine(t, term, 0, "a")
		wantLine(t, term, 1, "c")
		wantLine(t, term, 2, "d")
		wantLine(t, term, 3, "")
	})
	t.Run("su-sd", func(t *testing.T) {
		term := newTest(3, 4)
		feedTerm(term, "a\x1b[2;1Hb\x1b[3;1Hc\x1b[4;1Hd")
		feedTerm(term, "\x1b[1S")
		wantLine(t, term, 0, "b")
		wantLine(t, term, 2, "d")
		wantLine(t, term, 3, "")
		feedTerm(term, "\x1b[1T")
		wantLine(t, term, 0, "")
		wantLine(t, term, 1, "b")
	})
}

func TestCSIMovementCNLCPL(t *testing.T) {
	term := newTest(10, 5)
	feedTerm(term, "\x1b[3;4H\x1b[2E")
	wantCursor(t, term, 0, 4)
	feedTerm(term, "\x1b[2F")
	wantCursor(t, term, 0, 2)
	feedTerm(term, "\x1b[5G")
	wantCursor(t, term, 4, 2)
	feedTerm(term, "\x1b[1d")
	wantCursor(t, term, 4, 0)
	feedTerm(term, "\x1b[2e")
	wantCursor(t, term, 4, 2)
	feedTerm(term, "\x1b[3a")
	wantCursor(t, term, 7, 2)
	feedTerm(term, "\x1b[2\x60")
	wantCursor(t, term, 1, 2)
}

func TestCSITabs(t *testing.T) {
	term := newTest(20, 2)
	feedTerm(term, "\x1b[2I")
	wantCursor(t, term, 16, 0)
	feedTerm(term, "\x1b[1Z")
	wantCursor(t, term, 8, 0)
	feedTerm(term, "\x1b[0g")
	feedTerm(term, "\x1b[1;1H\x1b[8C\x1b[1Z")
	wantCursor(t, term, 0, 0)
	feedTerm(term, "\x1b[3g\x1b[1;1H\x1b[I")
	wantCursor(t, term, 19, 0)
}

func TestCSISaveRestore(t *testing.T) {
	term := newTest(6, 3)
	feedTerm(term, "\x1b[2;2H\x1b[s\x1b[3;3H\x1b[u")
	wantCursor(t, term, 1, 1)
}

func TestCSIDeviceReports(t *testing.T) {
	term := newTest(20, 5)
	feedTerm(term, "\x1b[2;3H")
	feedTerm(term, "\x1b[5n")
	if got := string(term.TakeResponses()); got != "\x1b[0n" {
		t.Fatalf("DSR 5 = %q", got)
	}
	feedTerm(term, "\x1b[>c")
	if got := string(term.TakeResponses()); got != "\x1b[>1;10;0c" {
		t.Fatalf("DA2 = %q", got)
	}
	feedTerm(term, "\x1b[?6n")
	if got := string(term.TakeResponses()); got != "\x1b[?2;3R" {
		t.Fatalf("DECXCPR = %q", got)
	}
	feedTerm(term, "\x1b[5x")
	if got := string(term.TakeResponses()); !strings.Contains(got, "112;112;1;0x") {
		t.Fatalf("DECREQTPARM = %q", got)
	}
	feedTerm(term, "\x1b[?999$p")
	if got := string(term.TakeResponses()); got != "\x1b[?999;0$y" {
		t.Fatalf("DECRQM unknown = %q", got)
	}
	feedTerm(term, "\x1b[99$p")
	if got := string(term.TakeResponses()); got != "\x1b[99;0$y" {
		t.Fatalf("DECRQM ANSI unknown = %q", got)
	}
}

func TestCSIWindowOps(t *testing.T) {
	term := newTest(80, 24)
	feedTerm(term, "\x1b[11t\x1b[18t\x1b[19t")
	got := string(term.TakeResponses())
	for _, want := range []string{"\x1b[1t", "\x1b[8;24;80t", "\x1b[9;24;80t"} {
		if !strings.Contains(got, want) {
			t.Fatalf("window report missing %q in %q", want, got)
		}
	}
	term.SetTitle("one")
	feedTerm(term, "\x1b[22t\x1b]2;two\x07")
	if term.Title() != "two" {
		t.Fatal("title push")
	}
	feedTerm(term, "\x1b[23t")
	if term.Title() != "one" {
		t.Fatalf("title pop = %q", term.Title())
	}
}

func TestCSICursorStyles(t *testing.T) {
	term := newTest(4, 2)
	cases := []struct {
		n     int
		style CursorStyle
		blink bool
	}{
		{0, CursorBlock, true},
		{1, CursorBlock, true},
		{2, CursorBlock, false},
		{3, CursorUnderline, true},
		{4, CursorUnderline, false},
		{5, CursorBar, true},
		{6, CursorBar, false},
	}
	for _, tc := range cases {
		feedTerm(term, fmt.Sprintf("\x1b[%d q", tc.n))
		c := term.Cursor()
		if c.Style != tc.style || c.Blink != tc.blink {
			t.Fatalf("style %d = %+v", tc.n, c)
		}
	}
}

func TestCSIMarginsValidity(t *testing.T) {
	term := newTest(10, 5)
	feedTerm(term, "\x1b[2;4r")
	feedTerm(term, "\x1b[5;3r")
	top, bottom, _, _ := term.Screen().Margins()
	if top != 1 || bottom != 3 {
		t.Fatalf("invalid DECSTBM changed margins to %d,%d", top, bottom)
	}
	feedTerm(term, "\x1b[?69h\x1b[3;6s")
	feedTerm(term, "\x1b[9;2s")
	_, _, left, right := term.Screen().Margins()
	if left != 2 || right != 5 {
		t.Fatalf("invalid DECSLRM changed margins to %d,%d", left, right)
	}
	feedTerm(term, "\x1b[?69l")
	if _, _, left, right := term.Screen().Margins(); left != 0 || right != 9 {
		t.Fatalf("69l did not reset margins: %d,%d", left, right)
	}
	feedTerm(term, "\x1b[0;0r")
	if top, bottom, _, _ := term.Screen().Margins(); top != 0 || bottom != 4 {
		t.Fatalf("0;0r did not reset margins: %d,%d", top, bottom)
	}
}

func TestCSIAltScreenVariants(t *testing.T) {
	term := newTest(8, 3)
	feedTerm(term, "main\x1b[?1047halt\x1b[?1047l")
	wantLine(t, term, 0, "main")
	feedTerm(term, "\x1b[?1047h")
	wantLine(t, term, 0, "")
	feedTerm(term, "\x1b[?1047l")

	feedTerm(term, "\x1b[2;2H\x1b[?1048h\x1b[3;3H\x1b[?1048l")
	wantCursor(t, term, 1, 1)
}
