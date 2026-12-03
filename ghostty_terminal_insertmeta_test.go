package govt

import "testing"

func TestGhosttyTerminalInsertRegionMetadata(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("AAAAAAAAAAAA")
	scr := term.Screen()
	scr.lines[1].Wrapped = true
	scr.lines[1].Prompt = SemanticPromptStartKind
	term.WriteString("\x1b[2;1H\x1b[10L")
	row := scr.lines[1]
	if row.Wrapped || row.Prompt != SemanticPromptNone {
		t.Fatalf("row = %+v", row)
	}
}

func TestGhosttyTerminalDeleteRegionMetadata(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("AAAAAAAAAAAA")
	scr := term.Screen()
	scr.lines[2].Wrapped = true
	scr.lines[2].Prompt = SemanticPromptStartKind
	term.WriteString("\x1b[3;1H\x1b[10M")
	row := scr.lines[2]
	if row.Wrapped || row.Prompt != SemanticPromptNone {
		t.Fatalf("row = %+v", row)
	}
}

func TestGhosttyTerminalInsertBlankPrompt(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("$")
	scr := term.Screen()
	scr.lines[0].Prompt = SemanticPromptStartKind
	term.WriteString("\x1b[1;1H\x1b[L")
	row := scr.lines[2]
	if row.Wrapped || row.Prompt != SemanticPromptNone {
		t.Fatalf("row = %+v", row)
	}
}
