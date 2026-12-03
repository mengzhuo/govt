package govt

import "testing"

// Ghostty: "Screen cursorCopy hyperlink copy"
func TestGhosttyScreenCursorCopyHyperlinkCopy(t *testing.T) {
	a := New(Options{Cols: 10, Rows: 10})
	b := New(Options{Cols: 10, Rows: 10})
	a.WriteString("\x1b]8;;https://example.com/\x1b\\")
	wantID, wantURI := a.ActiveHyperlink()
	if wantID == 0 || wantURI != "https://example.com/" {
		t.Fatalf("source hyperlink = %d %q", wantID, wantURI)
	}
	b.CopyCursorFrom(a)
	gotID, gotURI := b.ActiveHyperlink()
	if gotID != wantID || gotURI != wantURI {
		t.Fatalf("target hyperlink = %d %q, want %d %q", gotID, gotURI, wantID, wantURI)
	}
}

// Ghostty: "Screen cursorCopy hyperlink copy disabled"
func TestGhosttyScreenCursorCopyHyperlinkDisabled(t *testing.T) {
	a := New(Options{Cols: 10, Rows: 10})
	b := New(Options{Cols: 10, Rows: 10})
	a.WriteString("\x1b]8;;https://example.com/\x1b\\")
	b.CopyCursorFromHyperlink(a, false)
	if id, _ := b.ActiveHyperlink(); id != 0 {
		t.Fatalf("hyperlink copied: %d", id)
	}
}
