package govt

import "testing"

// Ghostty: "Screen style basics"
func TestGhosttyScreenStyleBasics(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24, MaxScrollback: 1000})
	term.WriteString("\x1b[1m")
	if !term.Screen().Pen().Has(AttrBold) {
		t.Fatal("bold")
	}
	term.WriteString("\x1b[3m")
	pen := term.Screen().Pen()
	if !pen.Has(AttrItalic) {
		t.Fatal("italic")
	}
}

// Ghostty: "Screen setAttributes applies several attributes with one style"
func TestGhosttyScreenSetAttributes(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24, MaxScrollback: 1000})
	term.WriteString("\x1b[1;3;38;5;100m")
	pen := term.Screen().Pen()
	if !pen.Has(AttrBold) || !pen.Has(AttrItalic) || pen.FG != PaletteColor(100) {
		t.Fatalf("pen = %+v", pen)
	}
	term.WriteString("\x1b[0;1;3;38;5;100m")
	if pen := term.Screen().Pen(); !pen.Has(AttrBold) || !pen.Has(AttrItalic) || pen.FG != PaletteColor(100) {
		t.Fatalf("repeat pen = %+v", pen)
	}
	term.WriteString("\x1b[1;0m")
	if !term.Screen().Pen().IsDefault() {
		t.Fatal("reset")
	}
	term.WriteString("\x1b[1m\x1b[m")
	if !term.Screen().Pen().IsDefault() {
		t.Fatal("empty reset")
	}
}

// Ghostty: "Screen setAttributes failure restores the previous style" is an
// allocator fault-injection test; Go's style representation does not intern.
func TestGhosttyScreenSetAttributesFailure(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	term.WriteString("\x1b[1m")
	term.Screen().SetStyleAllocFailure(func() bool { return true })
	term.WriteString("\x1b[31m")
	if !term.Screen().Pen().Has(AttrBold) || term.Screen().Pen().FG != ColorDefault {
		t.Fatalf("pen = %+v", term.Screen().Pen())
	}
	term.Screen().SetStyleAllocFailure(nil)
	term.WriteString("\x1b[31m")
	if term.Screen().Pen().FG == ColorDefault {
		t.Fatal("fg not applied")
	}
}

// Ghostty: "Screen style reset to default"
func TestGhosttyScreenStyleReset(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24, MaxScrollback: 1000})
	term.WriteString("\x1b[1m\x1b[22m")
	if !term.Screen().Pen().IsDefault() {
		t.Fatal("reset bold")
	}
}

// Ghostty: "Screen style reset with unset"
func TestGhosttyScreenStyleUnset(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24, MaxScrollback: 1000})
	term.WriteString("\x1b[1m\x1b[0m")
	if !term.Screen().Pen().IsDefault() {
		t.Fatal("unset")
	}
}

// Ghostty: "Screen clearRows active one line"
func TestGhosttyScreenClearRowsOne(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24, MaxScrollback: 1000})
	term.WriteString("hello, world")
	term.WriteString("\x1b[2J")
	if got := ghosttyScreenText(term, false); got != "" {
		t.Fatalf("text = %q", got)
	}
}

// Ghostty: "Screen clearRows active multi line"
func TestGhosttyScreenClearRowsMulti(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24, MaxScrollback: 1000})
	term.WriteString("hello\r\nworld")
	term.WriteString("\x1b[2J")
	if got := ghosttyScreenText(term, false); got != "" {
		t.Fatalf("text = %q", got)
	}
}

// Ghostty: "Screen clearRows active styled line"
func TestGhosttyScreenClearRowsStyled(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24, MaxScrollback: 1000})
	term.WriteString("\x1b[1mhello world\x1b[0m\x1b[2J")
	if got := ghosttyScreenText(term, false); got != "" {
		t.Fatalf("text = %q", got)
	}
}
