package govt

import "testing"

func TestGhosttyScreenEraseActiveMetadata(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	scr := term.Screen()
	scr.lines[2].Prompt = SemanticPromptStartKind
	scr.lines[2].Wrapped = true
	scr.EraseActive(0)
	if scr.lines[2].Prompt != SemanticPromptNone || scr.lines[2].Wrapped {
		t.Fatalf("bottom = %+v", scr.lines[2])
	}
}

func TestGhosttyScreenScrollClearMetadata(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	scr := term.Screen()
	scr.lines[0].Prompt = SemanticPromptStartKind
	scr.lines[0].Wrapped = true
	scr.ScrollClear()
	for i, row := range scr.lines {
		if row.Prompt != SemanticPromptNone || row.Wrapped {
			t.Fatalf("row %d = %+v", i, row)
		}
	}
}

func TestGhosttyScreenEraseActiveDirty(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.ClearDirty()
	term.Screen().EraseActive(0)
	for y := 0; y < 3; y++ {
		if !term.IsDirty(y) {
			t.Fatalf("row %d clean", y)
		}
	}
}

func TestGhosttyScreenEraseActiveClamp(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.Screen().EraseActive(100)
	if got := ghosttyScreenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenEraseActiveNegative(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.Screen().EraseActive(-1)
	if got := ghosttyScreenText(term, true); got != "2\n3" {
		t.Fatalf("text = %q", got)
	}
}
