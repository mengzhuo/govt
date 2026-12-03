package selection

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func TestGhosttyScreenCloneWideClamp(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 3})
	term.WriteString("😀😀")
	sel := NewAt(term, Point{Row: 0, Col: 0})
	sel.ExtendAt(term, Point{Row: 0, Col: 4})
	clone, csel := CloneWithSelection(term, 0, 0, sel)
	if got := csel.TextTrim(clone, false); got != "😀😀" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenCloneWideTail(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 3})
	term.WriteString("😀BC")
	sel := NewAt(term, Point{Row: 0, Col: 0})
	sel.ExtendAt(term, Point{Row: 0, Col: 1})
	clone, csel := CloneWithSelection(term, 0, 0, sel)
	if got := csel.TextTrim(clone, false); got != "😀" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenCloneWideStartTail(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 3})
	term.WriteString("😀BC")
	sel := NewAt(term, Point{Row: 0, Col: 1})
	sel.ExtendAt(term, Point{Row: 0, Col: 2})
	clone, csel := CloneWithSelection(term, 0, 0, sel)
	if got := csel.TextTrim(clone, false); got != "😀B" {
		t.Fatalf("text = %q", got)
	}
}
