package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenResizePromptWrapped(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	term.SemanticPrompt(SemanticPromptStartAction)
	term.WriteString("P1-abcdefghijk$ ")
	term.Resize(5, 5)
	if p := term.RowPrompt(0); p != SemanticPromptContinuation && p != SemanticPromptStartKind {
		t.Fatalf("row0 = %v", p)
	}
	if p := term.RowPrompt(2); p != SemanticPromptNone {
		t.Fatalf("row2 = %v", p)
	}
}
