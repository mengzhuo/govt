package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenEraseActiveMetadata(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	scr := term.Screen()
	scr.Row(2).Prompt = SemanticPromptStartKind
	scr.Row(2).Wrapped = true
	scr.EraseActive(0)
	if scr.Row(2).Prompt != SemanticPromptNone || scr.Row(2).Wrapped {
		t.Fatalf("bottom = %+v", scr.Row(2))
	}
}

func TestScreenScrollClearMetadata(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	scr := term.Screen()
	scr.Row(0).Prompt = SemanticPromptStartKind
	scr.Row(0).Wrapped = true
	scr.ScrollClear()
	for i := 0; i < scr.Rows(); i++ {
		row := scr.Row(i)
		if row.Prompt != SemanticPromptNone || row.Wrapped {
			t.Fatalf("row %d = %+v", i, row)
		}
	}
}

func TestScreenEraseActiveDirty(t *testing.T) {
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

func TestScreenEraseActiveClamp(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.Screen().EraseActive(100)
	if got := screenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestScreenEraseActiveNegative(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.Screen().EraseActive(-1)
	if got := screenText(term, true); got != "2\n3" {
		t.Fatalf("text = %q", got)
	}
}
