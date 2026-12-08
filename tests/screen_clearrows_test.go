package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenClearRows(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.Screen().ClearRows(0, 1)
	if got := screenText(term, true); got != "\n\n3" {
		t.Fatalf("text = %q", got)
	}
	if !term.Screen().Row(0).Blank || !term.Screen().Row(1).Blank {
		t.Fatal("rows not blank")
	}
}

func TestScreenClearRowsClamp(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.Screen().ClearRows(-5, 100)
	if got := screenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestScreenClearRowsMetadata(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2")
	scr := term.Screen()
	scr.Row(0).Wrapped = true
	scr.Row(0).Prompt = SemanticPromptStartKind
	scr.ClearRows(0, 1)
	if scr.Row(0).Wrapped || scr.Row(0).Prompt != SemanticPromptNone {
		t.Fatalf("row0 = %+v", scr.Row(0))
	}
	if scr.Row(1).Wrapped || scr.Row(1).Prompt != SemanticPromptNone {
		t.Fatalf("row1 = %+v", scr.Row(1))
	}
}

func TestScreenClearRowsDirty(t *testing.T) {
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

func TestScreenClearRowsInverted(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.Screen().ClearRows(2, 1)
	if got := screenText(term, true); got != "1\n2\n3" {
		t.Fatalf("text = %q", got)
	}
}

func TestScreenScrollClearAgain(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.Screen().ScrollClear()
	term.Screen().ScrollClear()
	if got := viewportText(term); got != "" {
		t.Fatalf("text = %q", got)
	}
	if term.ScrollbackLen() != 3 {
		t.Fatalf("history = %d", term.ScrollbackLen())
	}
}
