package govt

import "testing"

func TestGhosttyTerminalSemanticPromptKindC(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticPromptStartAction, "k=c")
	if p := term.RowPrompt(0); p != SemanticPromptContinuation {
		t.Fatalf("prompt = %v", p)
	}
}

func TestGhosttyTerminalSemanticPromptKindI(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticPromptStartAction, "k=i")
	if p := term.RowPrompt(0); p != SemanticPromptStartKind {
		t.Fatalf("prompt = %v", p)
	}
}

func TestGhosttyTerminalSemanticPromptKindS(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticPromptStartAction, "k=s")
	if p := term.RowPrompt(0); p != SemanticPromptContinuation {
		t.Fatalf("prompt = %v", p)
	}
}
