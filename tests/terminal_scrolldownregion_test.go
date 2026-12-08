package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalScrollDownRegion(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC123\r\nDEF456\r\nGHI789")
	term.WriteString("\x1b[?69h\x1b[2;4s\x1b[2;2H\x1b[T")
	if got := screenText(term, true); got != "A   23\nDBC156\nGEF489\n HI7" {
		t.Fatalf("text = %q", got)
	}
}
