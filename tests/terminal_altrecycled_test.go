package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalAltRecycled(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[?1049hAAAAAAA")
	scr := term.Screen()
	scr.Row(0).Wrapped = true
	scr.Row(0).Prompt = SemanticPromptStartKind
	term.WriteString("\x1b[S")
	row := scr.Row(2)
	if row.Wrapped || row.Prompt != SemanticPromptNone {
		t.Fatalf("row = %+v", row)
	}
}

func TestTerminalScrollRecycled(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("AAAAAAA")
	scr := term.Screen()
	scr.Row(0).Wrapped = true
	scr.Row(0).Prompt = SemanticPromptStartKind
	term.WriteString("\x1b[S")
	row := scr.Row(2)
	if row.Wrapped || row.Prompt != SemanticPromptNone {
		t.Fatalf("row = %+v", row)
	}
}
