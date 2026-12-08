package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalPwdCurrent(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b]7;file:///tmp/a\x1b\\")
	if got := term.Pwd(); got != "/tmp/a" {
		t.Fatalf("pwd = %q", got)
	}
	term.WriteString("\x1b]7;file:///tmp/a\x1b\\")
	if got := term.Pwd(); got != "/tmp/a" {
		t.Fatalf("pwd2 = %q", got)
	}
}

func TestTerminalTitleCurrent(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b]0;title\x1b\\")
	if got := term.Title(); got != "title" {
		t.Fatalf("title = %q", got)
	}
	term.WriteString("\x1b]0;title\x1b\\")
	if got := term.Title(); got != "title" {
		t.Fatalf("title2 = %q", got)
	}
}

func TestTerminalTitleEmpty(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b]0;title\x1b\\\x1b]0;\x1b\\")
	if got := term.Title(); got != "" {
		t.Fatalf("title = %q", got)
	}
}

func TestTerminalPwdRoot(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b]7;file:///\x1b\\")
	if got := term.Pwd(); got != "/" {
		t.Fatalf("pwd = %q", got)
	}
}

func TestTerminalPwdEncoded(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b]7;file:///tmp/a%20b\x1b\\")
	if got := term.Pwd(); got != "/tmp/a b" {
		t.Fatalf("pwd = %q", got)
	}
}

func TestTerminalPwdWindows(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b]7;file:///C:/foo\x1b\\")
	if got := term.Pwd(); got != "C:/foo" {
		t.Fatalf("pwd = %q", got)
	}
}
