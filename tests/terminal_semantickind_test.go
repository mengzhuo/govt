package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalSemanticPromptKindC(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticPromptStartAction, "k=c")
	if p := term.RowPrompt(0); p != SemanticPromptContinuation {
		t.Fatalf("prompt = %v", p)
	}
}

func TestTerminalSemanticPromptKindI(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticPromptStartAction, "k=i")
	if p := term.RowPrompt(0); p != SemanticPromptStartKind {
		t.Fatalf("prompt = %v", p)
	}
}

func TestTerminalSemanticPromptKindS(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticPromptStartAction, "k=s")
	if p := term.RowPrompt(0); p != SemanticPromptContinuation {
		t.Fatalf("prompt = %v", p)
	}
}
