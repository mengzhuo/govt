package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalSingleRowLinefeed(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 1, MaxScrollback: 0})
	term.SetScrollbackMaxRows(0)
	term.WriteString("abc\x1bD")
	if got := viewportText(term); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalSingleRowLink(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 1})
	term.WriteString("\x1b]8;;https://a\x1b\\abc\x1bD")
	if got := term.Cell(0, 0).Link; got != 0 {
		t.Fatalf("link = %d", got)
	}
}

func TestTerminalSingleRowStyle(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 1})
	term.WriteString("\x1b[1mabc\x1bD")
	if got := term.Cell(0, 0).Style.Attrs; got != 0 {
		t.Fatalf("attrs = %v", got)
	}
}
