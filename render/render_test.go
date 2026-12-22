package render

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func TestCaptureAndDirty(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 3})
	term.WriteString("hello\r\nworld")
	f := Capture(term)
	if f.Revision != term.Revision() || f.Cols != 10 || f.Height != 3 {
		t.Fatalf("frame = %+v", f)
	}
	if f.Rows[0].Text() != "hello" || f.Rows[1].Text() != "world" {
		t.Fatalf("rows = %q %q", f.Rows[0].Text(), f.Rows[1].Text())
	}
	if !f.Dirty[0] || !f.Dirty[2] {
		t.Fatalf("dirty = %v", f.Dirty)
	}
	if f.Cell(0, 0).Rune != 'h' {
		t.Fatalf("cell = %+v", f.Cell(0, 0))
	}
	f.Rows[0].Cells[0].Rune = 'X'
	if term.Screen().Cell(0, 0).Rune != 'h' {
		t.Fatal("frame mutated terminal")
	}

	tr := &Tracker{}
	first := tr.Capture(term)
	second := tr.Capture(term)
	if second.Dirty[0] || second.Dirty[1] {
		t.Fatalf("unchanged dirty = %v", second.Dirty)
	}
	term.WriteString("\r\nx")
	third := tr.Capture(term)
	if !third.Dirty[2] {
		t.Fatalf("changed dirty = %v", third.Dirty)
	}
	if first.Rows[1].Text() != "world" {
		t.Fatal("first frame changed")
	}
}

func TestDiffAndRowBranches(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 1})
	term.WriteString("ab")
	f := Capture(term)
	if got := (Row{}).Text(); got != "" {
		t.Fatalf("empty row = %q", got)
	}
	if got := (Row{Cells: []govt.Cell{{Rune: 'a'}, {Cont: true}, {Rune: 0}, {Rune: 'b', Combining: govt.NewGrapheme(0x301)}}}).Text(); got != "a b\u0301" {
		t.Fatalf("row text = %q", got)
	}
	if got := (Row{Cells: []govt.Cell{{Rune: 'a'}}}).Cell(3); got.Rune != 0 {
		t.Fatalf("row cell = %+v", got)
	}
	if got := f.Cell(0, 2); got.Rune != 0 {
		t.Fatalf("frame cell = %+v", got)
	}
	if got := Diff(nil, f); !got.Dirty[0] {
		t.Fatalf("nil diff = %v", got.Dirty)
	}
	prev := f
	f2 := f
	f2.Cols = 4
	if got := Diff(&prev, f2); !got.Dirty[0] {
		t.Fatalf("dimension diff = %v", got.Dirty)
	}
	f2 = cloneFrame(f)
	f2.Rows[0].Cells[0].Style.Attrs |= govt.AttrBold
	f2.Rows[0].Gen++
	f2.Revision++
	if got := Diff(&prev, f2); !got.Dirty[0] {
		t.Fatalf("style diff = %v", got.Dirty)
	}
	f2 = cloneFrame(f)
	f2.Rows[0].Cells[0].Combining = govt.NewGrapheme(0x301)
	f2.Rows[0].Gen++
	f2.Revision++
	if got := Diff(&prev, f2); !got.Dirty[0] {
		t.Fatalf("combining diff = %v", got.Dirty)
	}
	f2 = cloneFrame(f)
	f2.Rows[0].Cells[0].Link = 2
	f2.Rows[0].Gen++
	f2.Revision++
	if got := Diff(&prev, f2); !got.Dirty[0] {
		t.Fatalf("link diff = %v", got.Dirty)
	}
	f2 = cloneFrame(f)
	f2.Rows[0].Cells[0].Semantic = govt.SemanticPrompt
	f2.Rows[0].Gen++
	f2.Revision++
	if got := Diff(&prev, f2); !got.Dirty[0] {
		t.Fatalf("semantic diff = %v", got.Dirty)
	}
	f2 = cloneFrame(f)
	f2.Rows[0].Cells[0].Protected = true
	f2.Rows[0].Gen++
	f2.Revision++
	if got := Diff(&prev, f2); !got.Dirty[0] {
		t.Fatalf("protected diff = %v", got.Dirty)
	}
	if got := Capture(nil); got.Rows != nil {
		t.Fatalf("nil capture = %+v", got)
	}
}

func cloneFrame(f Frame) Frame {
	if f.Palette != nil {
		p := *f.Palette
		f.Palette = &p
	}
	f.Rows = append([]Row(nil), f.Rows...)
	for i := range f.Rows {
		f.Rows[i].Cells = append([]govt.Cell(nil), f.Rows[i].Cells...)
	}
	return f
}

func TestCaptureScrolledViewport(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 2, MaxScrollback: 10})
	term.WriteString("a\r\nb\r\nc\r\nd")
	term.ScrollBy(1)
	f := Capture(term)
	if f.Viewport.Offset != 1 {
		t.Fatalf("viewport = %+v", f.Viewport)
	}
	if len(f.Rows) != 2 || f.Rows[0].Text() == "" {
		t.Fatalf("rows = %+v", f.Rows)
	}
}

func TestFrameThemeAndHyperlinks(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 2})
	term.SetPaletteColor(1, govt.RGBColor(1, 2, 3))
	term.SetDefaultColors(govt.RGBColor(4, 5, 6), govt.RGBColor(7, 8, 9), govt.RGBColor(10, 11, 12))
	term.WriteString("\x1b]8;;https://example.com\x1b\\x\x1b]8;;\x1b\\")
	f := Capture(term)
	if r, g, b := f.Palette[1].RGB(); r != 1 || g != 2 || b != 3 {
		t.Fatalf("palette = %d,%d,%d", r, g, b)
	}
	if f.DefaultFG != govt.RGBColor(4, 5, 6) || f.DefaultBG != govt.RGBColor(7, 8, 9) {
		t.Fatalf("defaults = %v %v", f.DefaultFG, f.DefaultBG)
	}
	if f.CursorColor != govt.RGBColor(10, 11, 12) {
		t.Fatalf("cursor = %v", f.CursorColor)
	}
	link := f.Rows[0].Cells[0].Link
	if link == 0 || f.Hyperlinks[link] != "https://example.com" {
		t.Fatalf("links = %v id %d", f.Hyperlinks, link)
	}
	p := *f.Palette
	f.Palette = &p
	f.Palette[1] = govt.RGBColor(0, 0, 0)
	if got := Capture(term).Hyperlinks[link]; got != "https://example.com" {
		t.Fatalf("later capture lost hyperlink: %q", got)
	}
	if r, _, _ := Capture(term).Palette[1].RGB(); r != 1 {
		t.Fatal("frame palette is not isolated")
	}
	prev := f
	term.SetDefaultColors(govt.RGBColor(20, 21, 22), govt.RGBColor(7, 8, 9), govt.RGBColor(10, 11, 12))
	next := Capture(term)
	got := Diff(&prev, next)
	for i := range got.Dirty {
		if !got.Dirty[i] {
			t.Fatalf("theme change did not dirty row %d", i)
		}
	}
}

func TestThemeAndHyperlinkDiff(t *testing.T) {
	term := govt.New(govt.Options{Cols: 4, Rows: 1})
	term.WriteString("\x1b]8;;https://a.example\x1b\\x\x1b]8;;\x1b\\")
	prev := Capture(term)
	f := cloneFrame(prev)
	f.Palette[0] = govt.RGBColor(9, 9, 9)
	f.Revision++
	if got := Diff(&prev, f); !got.Dirty[0] {
		t.Fatal("palette change not dirty")
	}
	f = cloneFrame(prev)
	f.Hyperlinks = map[uint32]string{1: "https://b.example"}
	f.Revision++
	if got := Diff(&prev, f); !got.Dirty[0] {
		t.Fatal("hyperlink change not dirty")
	}
}

func TestFrameBufferCapture(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 2})
	term.WriteString("hello")
	var b FrameBuffer
	f := b.Capture(term)
	if f.Rows[0].Text() != "hello" || !f.Dirty[0] || !f.Dirty[1] {
		t.Fatalf("first frame = %+v dirty=%v", f.Rows, f.Dirty)
	}
	term.WriteString("\rbye")
	g := b.Capture(term)
	if g.Rows[0].Text() != "byelo" || !g.Dirty[0] {
		t.Fatalf("second frame = %+v dirty=%v", g.Rows, g.Dirty)
	}
	term.Resize(5, 1)
	h := b.Capture(term)
	if h.Cols != 5 || h.Height != 1 || len(h.Rows) != 1 || h.Rows[0].Text() != "byelo" {
		t.Fatalf("resized frame = %+v", h)
	}
	if got := b.Capture(nil); got.Rows != nil {
		t.Fatalf("nil capture = %+v", got)
	}
}

func TestBufferedTracker(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 2})
	term.WriteString("hello")
	var tr BufferedTracker
	first := tr.Capture(term)
	if first.Rows[0].Text() != "hello" || !first.Dirty[0] || !first.Dirty[1] {
		t.Fatalf("first frame = %+v dirty=%v", first.Rows, first.Dirty)
	}
	second := tr.Capture(term)
	if second.Dirty[0] || second.Dirty[1] {
		t.Fatalf("unchanged dirty = %v", second.Dirty)
	}
	term.WriteString("\rbye")
	third := tr.Capture(term)
	if third.Rows[0].Text() != "byelo" || !third.Dirty[0] || third.Dirty[1] {
		t.Fatalf("third frame = %+v dirty=%v", third.Rows, third.Dirty)
	}
	term.WriteString("\nnext")
	fourth := tr.Capture(term)
	// LF keeps the cursor column: "next" lands at columns 3..6 of row 1.
	if fourth.Rows[1].Text() != "   next" || !fourth.Dirty[1] || fourth.Dirty[0] {
		t.Fatalf("fourth frame = %+v dirty=%v", fourth.Rows, fourth.Dirty)
	}
	if got := tr.Capture(nil); got.Rows != nil {
		t.Fatalf("nil capture = %+v", got)
	}
}

func TestAppendText(t *testing.T) {
	term := govt.New(govt.Options{Cols: 8, Rows: 2})
	term.WriteString("hi\r\ne\u0301你")
	f := Capture(term)
	var want []byte
	for i, r := range f.Rows {
		if i > 0 {
			want = append(want, '\n')
		}
		want = append(want, r.Text()...)
		if got := string(r.AppendText(nil)); got != r.Text() {
			t.Fatalf("row %d AppendText = %q, want %q", i, got, r.Text())
		}
	}
	buf := make([]byte, 0, 128)
	got := string(f.AppendText(buf))
	if got != string(want) {
		t.Fatalf("frame AppendText = %q, want %q", got, want)
	}
	if (Row{}).Text() != "" || string((Row{}).AppendText(nil)) != "" {
		t.Fatal("empty row text")
	}
}

func TestDiffIntoScratch(t *testing.T) {
	term := govt.New(govt.Options{Cols: 8, Rows: 2})
	term.WriteString("ab\r\ncd")
	prev := Capture(term)
	term.WriteString("\rxy")
	next := Capture(term)
	scratch := make([]bool, 2, 4)
	got := DiffInto(&prev, next, scratch)
	if &got.Dirty[0] != &scratch[0] {
		t.Fatal("DiffInto did not reuse scratch")
	}
	if got.Dirty[0] || !got.Dirty[1] {
		t.Fatalf("dirty = %v", got.Dirty)
	}
	got = DiffInto(&prev, next, scratch[:1])
	if &got.Dirty[0] != &scratch[0] {
		t.Fatal("diff should reuse a slice with sufficient capacity")
	}
	if len(got.Dirty) != 2 || got.Dirty[0] || !got.Dirty[1] {
		t.Fatalf("grown dirty = %v", got.Dirty)
	}
	// Insufficient capacity forces a fresh allocation.
	got = DiffInto(&prev, next, []bool{false})
	if &got.Dirty[0] == &scratch[0] {
		t.Fatal("undersized scratch should not alias")
	}
	if len(got.Dirty) != 2 || got.Dirty[0] || !got.Dirty[1] {
		t.Fatalf("allocated dirty = %v", got.Dirty)
	}
}
