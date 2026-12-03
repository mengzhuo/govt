package govt

import "testing"

func TestGhosttyScreenClearRows(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.Screen().ClearRows(0, 1)
	if got := ghosttyScreenText(term, true); got != "\n\n3" {
		t.Fatalf("text = %q", got)
	}
	if !term.Screen().lines[0].Blank || !term.Screen().lines[1].Blank {
		t.Fatal("rows not blank")
	}
}

func TestGhosttyScreenClearRowsClamp(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.Screen().ClearRows(-5, 100)
	if got := ghosttyScreenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenClearRowsMetadata(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2")
	scr := term.Screen()
	scr.lines[0].Wrapped = true
	scr.lines[0].Prompt = SemanticPromptStartKind
	scr.ClearRows(0, 1)
	if scr.lines[0].Wrapped || scr.lines[0].Prompt != SemanticPromptNone {
		t.Fatalf("row0 = %+v", scr.lines[0])
	}
	if scr.lines[1].Wrapped || scr.lines[1].Prompt != SemanticPromptNone {
		t.Fatalf("row1 = %+v", scr.lines[1])
	}
}

func TestGhosttyScreenClearRowsDirty(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.ClearDirty()
	term.Screen().ClearRows(1, 1)
	if !term.IsDirty(1) {
		t.Fatal("cleared row not dirty")
	}
	if term.IsDirty(0) || term.IsDirty(2) {
		t.Fatal("unexpected dirty row")
	}
}

func TestGhosttyScreenClearRowsInverted(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.Screen().ClearRows(2, 1)
	if got := ghosttyScreenText(term, true); got != "1\n2\n3" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenScrollClearAgain(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.Screen().ScrollClear()
	term.Screen().ScrollClear()
	if got := ghosttyViewportText(term); got != "" {
		t.Fatalf("text = %q", got)
	}
	if term.ScrollbackLen() != 3 {
		t.Fatalf("history = %d", term.ScrollbackLen())
	}
}
