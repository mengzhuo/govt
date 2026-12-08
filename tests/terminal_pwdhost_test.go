package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalPwdHost(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b]7;file://example.com/tmp/a\x1b\\")
	if got := term.Pwd(); got != "/tmp/a" {
		t.Fatalf("pwd = %q", got)
	}
}

func TestTerminalPwdLocalhost(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b]7;file://localhost/tmp/a\x1b\\")
	if got := term.Pwd(); got != "/tmp/a" {
		t.Fatalf("pwd = %q", got)
	}
}

func TestTerminalPwdQuery(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b]7;file:///tmp/a?x=1\x1b\\")
	if got := term.Pwd(); got != "/tmp/a" {
		t.Fatalf("pwd = %q", got)
	}
}

func TestTerminalPwdFragment(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b]7;file:///tmp/a#frag\x1b\\")
	if got := term.Pwd(); got != "/tmp/a" {
		t.Fatalf("pwd = %q", got)
	}
}
