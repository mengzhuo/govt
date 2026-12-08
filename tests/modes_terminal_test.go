package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalModeReports(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 2})
	feedTerm(term, "\x1b[?117$p")
	if got := string(term.TakeResponses()); got != "\x1b[?117;4$y" {
		t.Fatalf("DECECM = %q", got)
	}
	feedTerm(term, "\x1b[1$p")
	if got := string(term.TakeResponses()); got != "\x1b[1;4$y" {
		t.Fatalf("ANSI permanent = %q", got)
	}
	feedTerm(term, "\x1b[9$p")
	if got := string(term.TakeResponses()); got != "\x1b[9;0$y" {
		t.Fatalf("ANSI unknown = %q", got)
	}
	feedTerm(term, "\x1b[32772$p")
	if got := string(term.TakeResponses()); got != "\x1b[32772;0$y" {
		t.Fatalf("large = %q", got)
	}
	feedTerm(term, "\x1b[?1$p")
	if got := string(term.TakeResponses()); got != "\x1b[?1;2$y" {
		t.Fatalf("DEC reset = %q", got)
	}
}
