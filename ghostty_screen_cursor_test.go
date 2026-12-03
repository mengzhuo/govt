package govt

import "testing"

// Ghostty: "Screen cursorCopy x/y"
func TestGhosttyScreenCursorCopyXY(t *testing.T) {
	a := New(Options{Cols: 10, Rows: 10})
	b := New(Options{Cols: 10, Rows: 10})
	a.WriteString("\x1b[4;3H")
	b.CopyCursorFrom(a)
	if b.Cursor().X != 2 || b.Cursor().Y != 3 {
		t.Fatalf("cursor = %+v", b.Cursor())
	}
	b.WriteString("Hello")
	if got := ghosttyScreenText(b, false); got != "\n\n\n  Hello" {
		t.Fatalf("text = %q", got)
	}
}

// Ghostty: "Screen cursorCopy style deref"
func TestGhosttyScreenCursorCopyStyleDeref(t *testing.T) {
	a := New(Options{Cols: 10, Rows: 10})
	b := New(Options{Cols: 10, Rows: 10})
	b.WriteString("\x1b[1m")
	if !b.Screen().Pen().Has(AttrBold) {
		t.Fatal("target bold")
	}
	b.CopyCursorFrom(a)
	if b.Screen().Pen().Has(AttrBold) {
		t.Fatalf("style not dereferenced: %+v", b.Screen().Pen())
	}
}

// Ghostty: "Screen cursorCopy style copy"
func TestGhosttyScreenCursorCopyStyleCopy(t *testing.T) {
	a := New(Options{Cols: 10, Rows: 10})
	b := New(Options{Cols: 10, Rows: 10})
	a.WriteString("\x1b[1m")
	b.CopyCursorFrom(a)
	if !b.Screen().Pen().Has(AttrBold) {
		t.Fatalf("style not copied: %+v", b.Screen().Pen())
	}
}

// Ghostty: "Screen cursorCopy hyperlink deref"
func TestGhosttyScreenCursorCopyHyperlinkDeref(t *testing.T) {
	a := New(Options{Cols: 10, Rows: 10})
	b := New(Options{Cols: 10, Rows: 10})
	b.WriteString("\x1b]8;;https://example.com/\x1b\\")
	if id, _ := b.ActiveHyperlink(); id == 0 {
		t.Fatal("target hyperlink")
	}
	b.CopyCursorFrom(a)
	if id, _ := b.ActiveHyperlink(); id != 0 {
		t.Fatalf("hyperlink not dereferenced: %d", id)
	}
}

func TestGhosttyScreenCursorCopyNewPage(t *testing.T) {
	a := New(Options{Cols: 5, Rows: 3})
	a.WriteString("\x1b[1;38:2::1:2:3m\x1b]8;;https://a\x1b\\")
	b := New(Options{Cols: 5, Rows: 3})
	b.CopyCursorFrom(a)
	b.WriteString("X")
	if got := b.Cell(0, 0).Style.FG; got != RGBColor(1, 2, 3) {
		t.Fatalf("fg = %v", got)
	}
	id, uri := b.ActiveHyperlink()
	if id == 0 || uri != "https://a" {
		t.Fatalf("link = %d %q", id, uri)
	}
}
