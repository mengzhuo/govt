package govt

import "testing"

func TestGraphemeFamily(t *testing.T) {
	family := "👨\u200d👩\u200d👧"
	term := newTest(8, 2)
	feedTerm(term, family)
	if got := term.Screen().Cell(0, 0).Text(); got != family {
		t.Fatalf("cell = %q, want %q", got, family)
	}
	wantCursor(t, term, 2, 0)
}

func TestGraphemeFlag(t *testing.T) {
	flag := "🇨🇳"
	term := newTest(8, 2)
	feedTerm(term, flag)
	if got := term.Screen().Cell(0, 0).Text(); got != flag {
		t.Fatalf("cell = %q, want %q", got, flag)
	}
	wantCursor(t, term, 2, 0)
}

func TestGraphemeSkinTone(t *testing.T) {
	emoji := "👍🏽"
	term := newTest(8, 2)
	feedTerm(term, emoji)
	if got := term.Screen().Cell(0, 0).Text(); got != emoji {
		t.Fatalf("cell = %q, want %q", got, emoji)
	}
	wantCursor(t, term, 2, 0)
}

func TestGraphemeKeycap(t *testing.T) {
	keycap := "1\ufe0f\u20e3"
	term := newTest(8, 2)
	feedTerm(term, keycap)
	if got := term.Screen().Cell(0, 0).Text(); got != keycap {
		t.Fatalf("cell = %q, want %q", got, keycap)
	}
	wantCursor(t, term, 2, 0)
}

func TestGraphemeBreakOnNewline(t *testing.T) {
	term := newTest(8, 2)
	feedTerm(term, "a\u200d\r\n👩")
	if got := term.Screen().Cell(0, 0).Text(); got != "a\u200d" {
		t.Fatalf("cell = %q", got)
	}
	if got := term.Screen().Cell(0, 1).Text(); got != "👩" {
		t.Fatalf("next line cell = %q", got)
	}
	wantCursor(t, term, 2, 1)
}
