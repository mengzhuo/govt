package govt_test

import . "github.com/mengzhuo/govt"

import (
	"strings"
	"testing"
)

func viewportText(term *Terminal) string {
	top := term.TopHistoryRow()
	rows := term.Viewport().Rows
	var out []string
	for i := 0; i < rows && top+i < term.HistoryLen(); i++ {
		out = append(out, term.HistoryRow(top+i).Text())
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return strings.Join(out, "\n")
}

func TestScreenScrolling(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: -1})
	term.WriteString("\x1b[48:2::155:0:0m1ABCD\r\n2EFGH\r\n3IJKL\r\n")
	if got := viewportText(term); got != "2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
	if got := term.Cell(0, 2).Style.BG; got != RGBColor(155, 0, 0) {
		t.Fatalf("blank bg = %v", got)
	}
}

func TestScreenScrollingSingleNoScrollback(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 1, MaxScrollback: -1})
	term.WriteString("1ABCD\r\n")
	if got := viewportText(term); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestScreenScrollingSingleScrollback(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 1, MaxScrollback: 1})
	term.WriteString("1ABCD\r\n")
	if got := viewportText(term); got != "" {
		t.Fatalf("active = %q", got)
	}
	term.ScrollBy(1)
	if got := viewportText(term); got != "1ABCD" {
		t.Fatalf("scrollback = %q", got)
	}
}

func TestScreenScrollDownFromZero(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.ScrollBy(-1)
	if got := viewportText(term); got != "1ABCD\n2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
}

func TestScreenScrollbackEmpty(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 50})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.ScrollBy(1)
	if got := viewportText(term); got != "1ABCD\n2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
}

func TestScreenScrollbackMulti(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 3})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4ABCD\r\n5EFGH\r\n6IJKL")
	term.ScrollToRow(0)
	if got := viewportText(term); got != "1ABCD\n2EFGH\n3IJKL" {
		t.Fatalf("top = %q", got)
	}
	term.ScrollToBottom()
	if got := viewportText(term); got != "4ABCD\n5EFGH\n6IJKL" {
		t.Fatalf("bottom = %q", got)
	}
}

func TestScreenScrollPreservesViewport(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 3})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4ABCD\r\n5EFGH")
	term.ScrollBy(1)
	if got := viewportText(term); got != "2EFGH\n3IJKL\n4ABCD" {
		t.Fatalf("scrolled = %q", got)
	}
	term.WriteString("\r\n")
	if got := viewportText(term); got != "2EFGH\n3IJKL\n4ABCD" {
		t.Fatalf("after output = %q", got)
	}
}
