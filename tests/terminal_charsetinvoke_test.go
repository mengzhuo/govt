package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalInvokeCharset(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b)0\x60\x0e\x60\x60\x0f\x60")
	if got := screenText(term, true); got != "\x60◆◆\x60" {
		t.Fatalf("text = %q", got)
	}
}
