package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalPwdCallbackOnce(t *testing.T) {
	var got []string
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Pwd: func(s string) { got = append(got, s) }}})
	term.WriteString("\x1b]7;file:///tmp/a\x1b\\")
	term.WriteString("\x1b]7;file:///tmp/a\x1b\\")
	if len(got) != 1 || got[0] != "/tmp/a" {
		t.Fatalf("callbacks = %v", got)
	}
}

func TestTerminalPwdCallbackChange(t *testing.T) {
	var got []string
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Pwd: func(s string) { got = append(got, s) }}})
	term.WriteString("\x1b]7;file:///tmp/a\x1b\\")
	term.WriteString("\x1b]7;file:///tmp/b\x1b\\")
	if len(got) != 2 || got[0] != "/tmp/a" || got[1] != "/tmp/b" {
		t.Fatalf("callbacks = %v", got)
	}
}
