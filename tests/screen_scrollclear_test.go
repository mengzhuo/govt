package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

// Ghostty: "Screen: scroll and clear full screen"
func TestScreenScrollClearFull(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 5})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.Screen().ScrollClear()
	if got := screenText(term, true); got != "" {
		t.Fatalf("active = %q", got)
	}
	if got := screenText(term, false); got != "1ABCD\n2EFGH\n3IJKL" {
		t.Fatalf("all = %q", got)
	}
}

// Ghostty: "Screen: scroll and clear partial screen"
func TestScreenScrollClearPartial(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 5})
	term.WriteString("1ABCD\r\n2EFGH")
	term.Screen().ScrollClear()
	if got := screenText(term, true); got != "" {
		t.Fatalf("active = %q", got)
	}
	if got := screenText(term, false); got != "1ABCD\n2EFGH" {
		t.Fatalf("all = %q", got)
	}
}

// Ghostty: "Screen: scroll and clear empty screen"
func TestScreenScrollClearEmpty(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 5})
	term.Screen().ScrollClear()
	if got := screenText(term, false); got != "" {
		t.Fatalf("all = %q", got)
	}
}

// Ghostty: "Screen: scroll and clear ignore blank lines"
func TestScreenScrollClearIgnoreBlank(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 10})
	term.WriteString("1ABCD\r\n2EFGH")
	term.Screen().ScrollClear()
	term.WriteString("\x1b[H3ABCD\n")
	term.Screen().ScrollClear()
	term.WriteString("\x1b[HX")
	if got := screenText(term, false); got != "1ABCD\n2EFGH\n3ABCD\nX" {
		t.Fatalf("all = %q", got)
	}
}
