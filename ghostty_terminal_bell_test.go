package govt

import "testing"

func TestGhosttyTerminalBell(t *testing.T) {
	n := 0
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Bell: func() { n++ }}})
	term.WriteString("A\aB")
	if n != 1 {
		t.Fatalf("bell = %d", n)
	}
	if got := ghosttyViewportText(term); got != "AB" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalBellTwice(t *testing.T) {
	n := 0
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Bell: func() { n++ }}})
	term.WriteString("\a\a")
	if n != 2 {
		t.Fatalf("bell = %d", n)
	}
}
