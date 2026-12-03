package govt

import (
	"fmt"
	"testing"
)

func TestRectangleScroll(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 4})
	rows := []string{"ABCDEFGH", "IJKLMNOP", "QRSTUVWX", "YZABCDEF"}
	for y, s := range rows {
		feedTerm(term, fmt.Sprintf("\x1b[%d;1H%s", y+1, s))
	}
	feedTerm(term, "\x1b[?69h\x1b[3;6s")
	feedTerm(term, "\x1b[2;4r")
	feedTerm(term, "\x1b[1S")

	wantLine(t, term, 0, "ABCDEFGH")
	wantLine(t, term, 1, "IJSTUVOP")
	wantLine(t, term, 2, "QRABCDWX")
	wantLine(t, term, 3, "YZ    EF")
}

func TestRectangleInsertLines(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 4})
	for y, s := range []string{"ABCDEFGH", "IJKLMNOP", "QRSTUVWX", "YZABCDEF"} {
		feedTerm(term, fmt.Sprintf("\x1b[%d;1H%s", y+1, s))
	}
	feedTerm(term, "\x1b[?69h\x1b[3;6s\x1b[2;4r\x1b[2;1H\x1b[L")
	wantLine(t, term, 1, "IJ    OP")
	wantLine(t, term, 2, "QRKLMNWX")
	wantLine(t, term, 3, "YZSTUVEF")
}

func TestDECCOLMRequest(t *testing.T) {
	term := New(Options{Cols: 40, Rows: 4})
	var got int
	term.SetCallbacks(Callbacks{ResizeRequest: func(cols, rows int) { got = cols }})
	feedTerm(term, "hello\x1b[?3h")
	if got != 132 {
		t.Fatalf("resize request = %d", got)
	}
	wantLine(t, term, 0, "")
}
