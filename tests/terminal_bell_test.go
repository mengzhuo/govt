package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalBell(t *testing.T) {
	n := 0
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Bell: func() { n++ }}})
	term.WriteString("A\aB")
	if n != 1 {
		t.Fatalf("bell = %d", n)
	}
	if got := viewportText(term); got != "AB" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalBellTwice(t *testing.T) {
	n := 0
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Bell: func() { n++ }}})
	term.WriteString("\a\a")
	if n != 2 {
		t.Fatalf("bell = %d", n)
	}
}
