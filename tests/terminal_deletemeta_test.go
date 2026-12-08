package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalDeleteLinesCountMetadata(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("AAAAAAAAAAAA")
	scr := term.Screen()
	scr.Row(1).Prompt = SemanticPromptStartKind
	term.WriteString("\x1b[2;1H\x1b[10M")
	for y := 1; y < 5; y++ {
		row := scr.Row(y)
		if row.Wrapped || row.Prompt != SemanticPromptNone {
			t.Fatalf("row %d = %+v", y, row)
		}
	}
}

func TestTerminalDeleteBlankPrompt(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("$")
	scr := term.Screen()
	scr.Row(0).Prompt = SemanticPromptStartKind
	term.WriteString("\x1b[1;1H\x1b[M")
	row := scr.Row(2)
	if row.Wrapped || row.Prompt != SemanticPromptNone {
		t.Fatalf("row = %+v", row)
	}
}
