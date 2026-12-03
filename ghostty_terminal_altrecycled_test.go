package govt

import "testing"

func TestGhosttyTerminalAltRecycled(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[?1049hAAAAAAA")
	scr := term.Screen()
	scr.lines[0].Wrapped = true
	scr.lines[0].Prompt = SemanticPromptStartKind
	term.WriteString("\x1b[S")
	row := scr.lines[2]
	if row.Wrapped || row.Prompt != SemanticPromptNone {
		t.Fatalf("row = %+v", row)
	}
}

func TestGhosttyTerminalScrollRecycled(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("AAAAAAA")
	scr := term.Screen()
	scr.lines[0].Wrapped = true
	scr.lines[0].Prompt = SemanticPromptStartKind
	term.WriteString("\x1b[S")
	row := scr.lines[2]
	if row.Wrapped || row.Prompt != SemanticPromptNone {
		t.Fatalf("row = %+v", row)
	}
}
