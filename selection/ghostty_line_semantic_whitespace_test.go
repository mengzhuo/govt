package selection

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func TestGhosttyScreenSelectLineSemanticPromptWhitespace(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 10})
	term.WriteString("ABCDE\r\n")
	term.SemanticPrompt(govt.SemanticFreshLineNewPrompt)
	term.WriteString("A    ")
	term.SemanticPrompt(govt.SemanticEndInputStartOutput)
	term.WriteString("> ")
	sel := SelectLineBoundary(term, Point{Row: 1, Col: 1})
	if sel == nil {
		t.Fatal("nil")
	}
	if got := sel.TextTrim(term, false); got != "A" {
		t.Fatalf("text = %q", got)
	}
}
