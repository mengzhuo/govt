package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalInsertRegionMetadata(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("AAAAAAAAAAAA")
	scr := term.Screen()
	scr.Row(1).Wrapped = true
	scr.Row(1).Prompt = SemanticPromptStartKind
	term.WriteString("\x1b[2;1H\x1b[10L")
	row := scr.Row(1)
	if row.Wrapped || row.Prompt != SemanticPromptNone {
		t.Fatalf("row = %+v", row)
	}
}

func TestTerminalDeleteRegionMetadata(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("AAAAAAAAAAAA")
	scr := term.Screen()
	scr.Row(2).Wrapped = true
	scr.Row(2).Prompt = SemanticPromptStartKind
	term.WriteString("\x1b[3;1H\x1b[10M")
	row := scr.Row(2)
	if row.Wrapped || row.Prompt != SemanticPromptNone {
		t.Fatalf("row = %+v", row)
	}
}

func TestTerminalInsertBlankPrompt(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("$")
	scr := term.Screen()
	scr.Row(0).Prompt = SemanticPromptStartKind
	term.WriteString("\x1b[1;1H\x1b[L")
	row := scr.Row(2)
	if row.Wrapped || row.Prompt != SemanticPromptNone {
		t.Fatalf("row = %+v", row)
	}
}
