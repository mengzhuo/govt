package selection

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func TestGhosttyScreenSelectLineSemanticSame(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 5})
	term.SemanticPrompt(govt.SemanticFreshLineNewPrompt)
	term.WriteString("prompt text")
	sel := SelectLine(term, Point{Row: 1, Col: 2})
	if sel == nil {
		t.Fatal("nil selection")
	}
	if got := sel.TextTrim(term, false); got != "prompt text" {
		t.Fatalf("text = %q", got)
	}
}
