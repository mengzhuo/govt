package selection

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func TestGhosttyScreenSelectOutput(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 15})
	term.SemanticPrompt(govt.SemanticEndInputStartOutput)
	term.WriteString("output1\r\noutput1\r\n")
	term.SemanticPrompt(govt.SemanticFreshLineNewPrompt)
	term.WriteString("prompt2\r\n")
	term.SemanticPrompt(govt.SemanticEndPromptStartInput)
	term.WriteString("input2\r\n")
	term.SemanticPrompt(govt.SemanticEndInputStartOutput)
	term.WriteString("output2output2output2output2\r\noutput2")
	sel := SelectOutput(term, Point{Row: 1, Col: 1})
	if sel == nil || sel.TextTrim(term, false) != "output1\noutput1" {
		t.Fatalf("first = %v text=%q", sel, sel.TextTrim(term, false))
	}
}

func TestGhosttyScreenSelectOutputSecond(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 15})
	term.SemanticPrompt(govt.SemanticEndInputStartOutput)
	term.WriteString("output1\r\noutput1\r\n")
	term.SemanticPrompt(govt.SemanticFreshLineNewPrompt)
	term.WriteString("prompt2\r\n")
	term.SemanticPrompt(govt.SemanticEndPromptStartInput)
	term.WriteString("input2\r\n")
	term.SemanticPrompt(govt.SemanticEndInputStartOutput)
	term.WriteString("output2output2output2output2\r\noutput2\r\n")
	term.SemanticPrompt(govt.SemanticFreshLineNewPrompt)
	term.WriteString("$ ")
	term.SemanticPrompt(govt.SemanticEndPromptStartInput)
	term.WriteString("input3\r\n")
	term.SemanticPrompt(govt.SemanticEndInputStartOutput)
	term.WriteString("output3\r\noutput3\r\noutput3")
	sel := SelectOutput(term, Point{Row: 7, Col: 3})
	if sel == nil || sel.TextTrim(term, false) != "output2output2output2output2\noutput2" {
		t.Fatalf("second = %v %q", sel, sel.TextTrim(term, false))
	}
	if SelectOutput(term, Point{Row: 8, Col: 1}) != nil {
		t.Fatal("prompt selected as output")
	}
	third := SelectOutput(term, Point{Row: 10, Col: 2})
	if third == nil || third.TextTrim(term, false) != "output3\noutput3\noutput3" {
		t.Fatalf("third = %v", third)
	}
}
