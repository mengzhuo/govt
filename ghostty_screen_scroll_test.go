package govt

import (
	"strings"
	"testing"
)

func ghosttyViewportText(term *Terminal) string {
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

func TestGhosttyScreenScrolling(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: -1})
	term.WriteString("\x1b[48:2::155:0:0m1ABCD\r\n2EFGH\r\n3IJKL\r\n")
	if got := ghosttyViewportText(term); got != "2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
	if got := term.Cell(0, 2).Style.BG; got != RGBColor(155, 0, 0) {
		t.Fatalf("blank bg = %v", got)
	}
}

func TestGhosttyScreenScrollingSingleNoScrollback(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 1, MaxScrollback: -1})
	term.WriteString("1ABCD\r\n")
	if got := ghosttyViewportText(term); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenScrollingSingleScrollback(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 1, MaxScrollback: 1})
	term.WriteString("1ABCD\r\n")
	if got := ghosttyViewportText(term); got != "" {
		t.Fatalf("active = %q", got)
	}
	term.ScrollBy(1)
	if got := ghosttyViewportText(term); got != "1ABCD" {
		t.Fatalf("scrollback = %q", got)
	}
}

func TestGhosttyScreenScrollDownFromZero(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.ScrollBy(-1)
	if got := ghosttyViewportText(term); got != "1ABCD\n2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenScrollbackEmpty(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 50})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.ScrollBy(1)
	if got := ghosttyViewportText(term); got != "1ABCD\n2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenScrollbackMulti(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 3})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4ABCD\r\n5EFGH\r\n6IJKL")
	term.ScrollToRow(0)
	if got := ghosttyViewportText(term); got != "1ABCD\n2EFGH\n3IJKL" {
		t.Fatalf("top = %q", got)
	}
	term.ScrollToBottom()
	if got := ghosttyViewportText(term); got != "4ABCD\n5EFGH\n6IJKL" {
		t.Fatalf("bottom = %q", got)
	}
}

func TestGhosttyScreenScrollPreservesViewport(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 3})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4ABCD\r\n5EFGH")
	term.ScrollBy(1)
	if got := ghosttyViewportText(term); got != "2EFGH\n3IJKL\n4ABCD" {
		t.Fatalf("scrolled = %q", got)
	}
	term.WriteString("\r\n")
	if got := ghosttyViewportText(term); got != "2EFGH\n3IJKL\n4ABCD" {
		t.Fatalf("after output = %q", got)
	}
}
