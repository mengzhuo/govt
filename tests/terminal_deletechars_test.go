package govt_test

import "strconv"

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalDeleteChars(t *testing.T) {
	cases := []struct {
		param int
		want  string
	}{
		{2, "ADE"}, {3, "AE"}, {10, "A"}, {1, "ACDE"},
	}
	for _, tc := range cases {
		term := New(Options{Cols: 5, Rows: 5})
		term.WriteString("ABCDE\x1b[1;2H")
		term.WriteString("\x1b[" + strconv.Itoa(tc.param) + "P")
		if got := screenText(term, true); got != tc.want {
			t.Fatalf("param %d = %q", tc.param, got)
		}
	}
}

func TestTerminalDeleteCharsPending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE")
	if !term.Cursor().PendingWrap {
		t.Fatal("pending")
	}
	term.WriteString("\x1b[PX")
	if got := screenText(term, true); got != "ABCDX" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalDeleteCharsSimple(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC123\x1b[1;3H\x1b[2P")
	if got := screenText(term, true); got != "AB23" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalDeleteCharsBackground(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC123\x1b[1;3H\x1b[48:2::255:0:0m\x1b[2P")
	if got := screenText(term, true); got != "AB23" {
		t.Fatalf("text = %q", got)
	}
	for x := 8; x < 10; x++ {
		if got := term.Cell(x, 0).Style.BG; got != RGBColor(255, 0, 0) {
			t.Fatalf("cell %d bg = %v", x, got)
		}
	}
}
