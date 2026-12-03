package govt

import "testing"

func TestGhosttyTerminalDeleteLinesCountMetadata(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("AAAAAAAAAAAA")
	scr := term.Screen()
	scr.lines[1].Prompt = SemanticPromptStartKind
	term.WriteString("\x1b[2;1H\x1b[10M")
	for y := 1; y < 5; y++ {
		row := scr.lines[y]
		if row.Wrapped || row.Prompt != SemanticPromptNone {
			t.Fatalf("row %d = %+v", y, row)
		}
	}
}

func TestGhosttyTerminalDeleteBlankPrompt(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("$")
	scr := term.Screen()
	scr.lines[0].Prompt = SemanticPromptStartKind
	term.WriteString("\x1b[1;1H\x1b[M")
	row := scr.lines[2]
	if row.Wrapped || row.Prompt != SemanticPromptNone {
		t.Fatalf("row = %+v", row)
	}
}
