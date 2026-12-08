package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenScrollAboveLinks(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 10})
	term.WriteString("\x1b]8;;https://a\x1b\\1ABCD\x1b]8;;\x1b\\\r\n")
	term.WriteString("\x1b]8;;https://b\x1b\\2EFGH\x1b]8;;\x1b\\\r\n3IJKL")
	term.WriteString("\x1b[2;1H")
	term.Screen().CursorScrollAbove()
	if got := term.Cell(0, 0).Link; got == 0 {
		t.Fatal("row0 link lost")
	}
	if got := term.Cell(0, 2).Link; got != 0 {
		t.Fatal("row2 has link")
	}
}

func TestScreenScrollAboveLinksDense(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 10})
	term.WriteString("1ABCD\r\n")
	for i := 0; i < 5; i++ {
		term.WriteString("\x1b]8;id=x;https://a\x1b\\X\x1b]8;;\x1b\\")
	}
	term.WriteString("\r\n3IJKL")
	term.WriteString("\x1b[2;1H")
	term.Screen().CursorScrollAbove()
	for x := 0; x < 5; x++ {
		if term.Cell(x, 0).Link == 0 {
			t.Fatalf("cell %d lost link", x)
		}
	}
}
