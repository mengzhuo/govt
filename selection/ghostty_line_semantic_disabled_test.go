package selection

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func TestGhosttyScreenSelectLineSemanticDisabled(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 5})
	term.SemanticPrompt(govt.SemanticFreshLineNewPrompt)
	term.WriteString("$ ")
	term.SemanticPrompt(govt.SemanticEndPromptStartInput)
	term.WriteString("command")
	sel := SelectLine(term, Point{Row: 0, Col: 0})
	if sel == nil {
		t.Fatal("nil selection")
	}
	if got := sel.TextTrim(term, false); got != "$ command" {
		t.Fatalf("text = %q", got)
	}
}
