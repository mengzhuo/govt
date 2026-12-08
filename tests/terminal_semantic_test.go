package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalSemanticPrompt(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("hello")
	if c := term.Cell(4, 0); c.Semantic != SemanticPrompt {
		t.Fatalf("cell semantic = %v", c.Semantic)
	}
	if p := term.RowPrompt(0); p != SemanticPromptStartKind {
		t.Fatalf("prompt = %v", p)
	}
	term.SemanticPrompt(SemanticEndPromptStartInputEOL)
	term.WriteString("\r\nworld")
	if c := term.Cell(4, 1); c.Semantic != SemanticOutput {
		t.Fatalf("output semantic = %v", c.Semantic)
	}
	if p := term.RowPrompt(1); p != SemanticPromptNone {
		t.Fatalf("output prompt = %v", p)
	}
}

func TestTerminalSemanticContinuation(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("hello\r\n")
	term.SemanticPrompt(SemanticPromptStartAction)
	term.WriteString("world")
	if c := term.Cell(4, 1); c.Semantic != SemanticPrompt {
		t.Fatalf("cell = %v", c.Semantic)
	}
	if p := term.RowPrompt(1); p != SemanticPromptContinuation {
		t.Fatalf("prompt = %v", p)
	}
}

func TestTerminalSemanticPromptIndex(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPrompt(SemanticPromptStartAction)
	term.WriteString("hello\r\n")
	if p := term.RowPrompt(1); p != SemanticPromptContinuation {
		t.Fatalf("prompt = %v", p)
	}
	if term.Semantic() != SemanticPrompt {
		t.Fatalf("semantic = %v", term.Semantic())
	}
}

func TestTerminalSemanticInputIndex(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPrompt(SemanticPromptStartAction)
	term.WriteString("$ ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("echo\r\n")
	if p := term.RowPrompt(1); p != SemanticPromptContinuation {
		t.Fatalf("prompt = %v", p)
	}
	if term.Semantic() != SemanticInput {
		t.Fatalf("semantic = %v", term.Semantic())
	}
}

func TestTerminalSemanticOutputIndex(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPrompt(SemanticEndInputStartOutput)
	term.WriteString("out\r\n")
	if p := term.RowPrompt(1); p != SemanticPromptNone {
		t.Fatalf("prompt = %v", p)
	}
	if term.Semantic() != SemanticOutput {
		t.Fatalf("semantic = %v", term.Semantic())
	}
}
