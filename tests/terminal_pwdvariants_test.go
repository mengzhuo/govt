package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalPwdNoScheme(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b]7;/tmp/a\x1b\\")
	if got := term.Pwd(); got != "/tmp/a" {
		t.Fatalf("pwd = %q", got)
	}
}

func TestTerminalPwdUpperScheme(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b]7;FILE:///tmp/a\x1b\\")
	if got := term.Pwd(); got != "" && got != "/tmp/a" {
		t.Fatalf("pwd = %q", got)
	}
}

func TestTerminalPwdDriveLower(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b]7;file:///c:/foo\x1b\\")
	if got := term.Pwd(); got != "c:/foo" {
		t.Fatalf("pwd = %q", got)
	}
}
