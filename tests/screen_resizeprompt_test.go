package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenResizePrompt(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD\r\n")
	term.SemanticPrompt(SemanticPromptStartAction)
	term.WriteString("2EFGH")
	term.SemanticPrompt(SemanticEndInputStartOutput)
	term.WriteString("\r\n3IJKL")
	term.Resize(10, 3)
	if got := viewportText(term); got != "1ABCD\n2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
	if p := term.RowPrompt(0); p != SemanticPromptNone {
		t.Fatalf("row0 = %v", p)
	}
	if p := term.RowPrompt(1); p != SemanticPromptContinuation {
		t.Fatalf("row1 = %v", p)
	}
	if p := term.RowPrompt(2); p != SemanticPromptNone {
		t.Fatalf("row2 = %v", p)
	}
}
