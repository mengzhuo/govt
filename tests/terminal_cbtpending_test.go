package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalCBTPending(t *testing.T) {
	for _, wrapOnFill := range []bool{true, false} {
		term := New(Options{Cols: 6, Rows: 2})
		if wrapOnFill {
			term.WriteString("\x1b[?7h")
		} else {
			term.WriteString("\x1b[?7l")
		}
		term.WriteString("abcdef")
		term.WriteString("\x1b[?7l\x1b[Z")
		if !term.Cursor().PendingWrap {
			t.Fatalf("wrap=%v pending lost", wrapOnFill)
		}
		before := term.Cursor()
		term.WriteString("x")
		if term.Cursor().PendingWrap {
			t.Fatalf("wrap=%v pending not cleared before=%+v after=%+v", wrapOnFill, before, term.Cursor())
		}
		term.WriteString("\x1b[?7hy")
		if c := term.Cursor(); c.Y != 0 || c.X != 2 {
			t.Fatalf("wrap=%v cursor=%+v", wrapOnFill, c)
		}
		if got := viewportText(term); got != "xycdef" {
			t.Fatalf("text = %q", got)
		}
	}
}
