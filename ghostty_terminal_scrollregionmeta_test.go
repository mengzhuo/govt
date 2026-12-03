package govt

import "testing"

func TestGhosttyTerminalScrollRegionLinefeedMeta(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("AAAAAAAAAAAA")
	scr := term.Screen()
	scr.lines[1].Wrapped = true
	scr.lines[1].Prompt = SemanticPromptStartKind
	term.WriteString("\x1b[2;4r\x1b[4;1H\x1bD")
	row := scr.lines[3]
	if row.Wrapped || row.Prompt != SemanticPromptNone {
		t.Fatalf("row = %+v", row)
	}
}

func TestGhosttyTerminalInsertRegionLinefeedMeta(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("AAAAAAAAAAAA")
	scr := term.Screen()
	scr.lines[1].Wrapped = true
	scr.lines[1].Prompt = SemanticPromptStartKind
	term.WriteString("\x1b[2;1H\x1b[10L")
	for y := 1; y < 5; y++ {
		row := scr.lines[y]
		if row.Wrapped || row.Prompt != SemanticPromptNone {
			t.Fatalf("row %d = %+v", y, row)
		}
	}
}
