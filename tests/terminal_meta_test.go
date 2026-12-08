package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalSetTitleCurrent(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 1})
	term.SetTitle("Ghostty")
	term.SetTitle(term.Title())
	if got := term.Title(); got != "Ghostty" {
		t.Fatalf("title = %q", got)
	}
	term.SetTitle("")
	if got := term.Title(); got != "" {
		t.Fatalf("empty title = %q", got)
	}
}

func TestTerminalSetPwdCurrent(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 1})
	term.WriteString("\x1b]7;file:///tmp\x07")
	if got := term.Pwd(); got != "/tmp" {
		t.Fatalf("pwd = %q", got)
	}
	term.WriteString("\x1b]7;file:///tmp\x07")
	if got := term.Pwd(); got != "/tmp" {
		t.Fatalf("repeat pwd = %q", got)
	}
}
