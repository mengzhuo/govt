package govt

import "testing"

func TestGhosttyOSC133CAtZero(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPrompt(SemanticPromptStartAction)
	term.WriteString("$ echo \\\r\n")
	if p := term.RowPrompt(1); p != SemanticPromptContinuation {
		t.Fatalf("before = %v", p)
	}
	term.SemanticPrompt(SemanticEndInputStartOutput)
	if p := term.RowPrompt(1); p != SemanticPromptNone {
		t.Fatalf("after = %v", p)
	}
}

func TestGhosttyOSC133CNotZero(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPrompt(SemanticPromptStartAction)
	term.WriteString("$ \r\n")
	term.SemanticPrompt(SemanticPromptStartAction)
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndInputStartOutput)
	if p := term.RowPrompt(1); p != SemanticPromptContinuation {
		t.Fatalf("prompt = %v", p)
	}
}
