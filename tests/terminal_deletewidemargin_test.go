package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalDeleteWideRightMargin(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 3})
	term.WriteString("123456橋")
	term.WriteString("\x1b[?69h\x1b[2;7s\x1b[1;2H\x1b[P")
	if got := screenText(term, true); got != "13456" {
		t.Fatalf("text = %q", got)
	}
}
