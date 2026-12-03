package selection

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func TestGhosttyScreenSelectLineSemanticPromptInput(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 5})
	term.SemanticPrompt(govt.SemanticFreshLineNewPrompt)
	term.WriteString("$>")
	term.SemanticPrompt(govt.SemanticEndPromptStartInput)
	term.WriteString("command")
	prompt := SelectLineBoundary(term, Point{Row: 0, Col: 0})
	if prompt == nil || prompt.TextTrim(term, false) != "$>" {
		t.Fatalf("prompt = %v", prompt)
	}
	input := SelectLineBoundary(term, Point{Row: 0, Col: 5})
	if input == nil || input.TextTrim(term, false) != "command" {
		t.Fatalf("input = %v", input)
	}
}

func TestGhosttyScreenSelectLineSemanticInputOutput(t *testing.T) {
	term := govt.New(govt.Options{Cols: 20, Rows: 5})
	term.SemanticPrompt(govt.SemanticEndPromptStartInput)
	term.WriteString("hello")
	term.SemanticPrompt(govt.SemanticEndInputStartOutput)
	term.WriteString("world")
	in := SelectLineBoundary(term, Point{Row: 0, Col: 1})
	if in == nil || in.TextTrim(term, false) != "hello" {
		t.Fatalf("input = %v", in)
	}
	out := SelectLineBoundary(term, Point{Row: 0, Col: 7})
	if out == nil || out.TextTrim(term, false) != "world" {
		t.Fatalf("output = %v", out)
	}
}

func TestGhosttyScreenSelectLineSemanticUnwritten(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 1})
	term.SemanticPrompt(govt.SemanticFreshLineNewPrompt)
	term.WriteString("x\x1b[2Cm")
	if got := SelectLineBoundary(term, Point{Row: 0, Col: 1}); got != nil {
		t.Fatalf("col1 = %v", got)
	}
	if got := SelectLineBoundary(term, Point{Row: 0, Col: 2}); got != nil {
		t.Fatalf("col2 = %v", got)
	}
	if got := SelectLineBoundary(term, Point{Row: 0, Col: 0}); got == nil || got.TextTrim(term, false) != "x" {
		t.Fatalf("x = %v", got)
	}
	if got := SelectLineBoundary(term, Point{Row: 0, Col: 3}); got == nil || got.TextTrim(term, false) != "m" {
		t.Fatalf("m = %v", got)
	}
}
