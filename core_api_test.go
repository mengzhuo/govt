package govt

import (
	"fmt"
	"strings"
	"testing"
)

func findHistoryRow(t *testing.T, term *Terminal, want string) int {
	t.Helper()
	for i := 0; i < term.HistoryLen(); i++ {
		if term.HistoryRow(i).Text() == want {
			return i
		}
	}
	t.Fatalf("history row %q not found in %d rows", want, term.HistoryLen())
	return -1
}

func TestHistoryAccessors(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 10})
	rev := term.Revision()
	term.WriteString("one\r\ntwo\r\nthree\r\nfour")
	if term.Revision() == rev {
		t.Fatal("revision did not change after write")
	}
	row := findHistoryRow(t, term, "three")
	if got := term.HistoryCell(row, 0).Text(); got != "t" {
		t.Fatalf("history cell = %q", got)
	}
	rv := term.HistoryRow(row)
	if rv.Text() != "three" || rv.ID == 0 || term.RowID(row) != rv.ID {
		t.Fatalf("row view = %+v rowID = %d", rv, term.RowID(row))
	}
	rv.Cells[0].Rune = 'X'
	if got := term.HistoryRow(row).Text(); got != "three" {
		t.Fatalf("history row is not immutable: %q", got)
	}
	ref := term.HistoryRowRef(row)
	if ref.Text() != "three" || ref.ID != rv.ID || ref.Wrapped != rv.Wrapped || ref.Gen != rv.Gen {
		t.Fatalf("history row ref = %+v", ref)
	}
	if term.HistoryRowRef(-1).ID != 0 || term.Screen().HistoryRowRef(-1).ID != 0 {
		t.Fatal("out-of-range history row ref")
	}
	if got := term.HistoryRowText(row); got != "three" {
		t.Fatalf("HistoryRowText = %q", got)
	}
	if got := term.Screen().HistoryRowText(row); got != "three" {
		t.Fatalf("Screen.HistoryRowText = %q", got)
	}
	if term.HistoryRowText(-1) != "" || term.HistoryRowText(999) != "" {
		t.Fatal("out-of-range HistoryRowText")
	}
	called := 0
	term.WithHistoryRow(row, func(rv RowView) {
		called++
		if rv.Text() != "three" || rv.ID == 0 || rv.Text() != term.HistoryRowText(row) {
			t.Fatalf("WithHistoryRow view = %+v", rv)
		}
	})
	term.Screen().WithHistoryRow(row, func(rv RowView) {
		called++
		if rv.Text() != "three" {
			t.Fatalf("Screen.WithHistoryRow view = %+v", rv)
		}
	})
	term.WithHistoryRow(-1, func(rv RowView) {
		called++
		if len(rv.Cells) != 0 {
			t.Fatalf("invalid row view = %+v", rv)
		}
	})
	term.WithHistoryRow(0, nil)
	if called != 3 {
		t.Fatalf("WithHistoryRow calls = %d", called)
	}
	if term.HistoryCell(-1, 0).Rune != 0 || term.HistoryRow(-1).ID != 0 {
		t.Fatal("out-of-range history access")
	}
}

func TestRowIDAcrossWrapAndReflow(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 10})
	term.WriteString(strings.Repeat("a", 25))
	if term.HistoryLen() < 3 {
		t.Fatalf("history len = %d", term.HistoryLen())
	}
	id := term.RowID(0)
	if id == 0 {
		t.Fatal("zero row ID")
	}
	for i := 0; i < term.HistoryLen(); i++ {
		if got := term.RowID(i); got != id {
			t.Fatalf("wrapped row %d ID = %d, want %d", i, got, id)
		}
	}
	term.Resize(5, 3)
	if term.HistoryLen() < 5 {
		t.Fatalf("reflow history len = %d", term.HistoryLen())
	}
	for i := 0; i < term.HistoryLen(); i++ {
		if got := term.RowID(i); got != id {
			t.Fatalf("reflowed row %d ID = %d, want %d", i, got, id)
		}
	}
}

func TestViewport(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 100})
	for i := 0; i < 12; i++ {
		fmt.Fprintf(term, "row%d\r\n", i)
	}
	if !term.AtBottom() || term.Viewport().Offset != 0 {
		t.Fatalf("initial viewport = %+v", term.Viewport())
	}
	term.ScrollBy(2)
	if term.AtBottom() || term.Viewport().Offset != 2 {
		t.Fatalf("scrolled viewport = %+v", term.Viewport())
	}
	top := term.TopHistoryRow()
	if top != term.HistoryLen()-term.Viewport().Rows-2 {
		t.Fatalf("top = %d", top)
	}
	term.ScrollToBottom()
	if !term.AtBottom() {
		t.Fatal("scroll to bottom")
	}
	term.ScrollToRow(0)
	if term.Viewport().Offset == 0 {
		t.Fatal("scroll to first row did not move")
	}
	term.ScrollBy(-1000)
	if !term.AtBottom() {
		t.Fatal("negative scroll did not clamp to bottom")
	}
}

func TestDefaultCursorAndModeState(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 3})
	term.SetDefaultCursor(CursorBar, false)
	term.Reset()
	if c := term.Cursor(); c.Style != CursorBar || c.Blink {
		t.Fatalf("reset cursor = %+v", c)
	}
	term.WriteString("\x1b[?1h\x1b[?2004h\x1b[?1000h\x1b[?1006h")
	ms := term.ModeState()
	if !ms.ApplicationCursor || !ms.BracketedPaste || !ms.SGRMouse || ms.MouseTracking != MouseTrackingButton {
		t.Fatalf("mode state = %+v", ms)
	}
}

func TestFillCellStyle(t *testing.T) {
	cells := make([]Cell, 32)
	style := Style{FG: RGBColor(1, 2, 3), BG: RGBColor(4, 5, 6), Attrs: AttrBold}
	fillCellStyle(cells, style)
	for i, c := range cells {
		if c.Rune != 0 || c.Link != 0 || c.Wide || c.Cont || c.Style != style || c.CombiningLen() != 0 {
			t.Fatalf("cell %d = %+v", i, c)
		}
	}
}

func BenchmarkFillCellStyle(b *testing.B) {
	cells := make([]Cell, 4096)
	style := Style{FG: RGBColor(1, 2, 3), BG: RGBColor(4, 5, 6), Attrs: AttrBold}
	b.SetBytes(int64(len(cells) * 40))
	for b.Loop() {
		fillCellStyle(cells, style)
	}
}

func BenchmarkFillCellStyleScalar(b *testing.B) {
	cells := make([]Cell, 4096)
	style := Style{FG: RGBColor(1, 2, 3), BG: RGBColor(4, 5, 6), Attrs: AttrBold}
	b.SetBytes(int64(len(cells) * 40))
	for b.Loop() {
		for j := range cells {
			cells[j] = Cell{Style: style}
		}
	}
}
