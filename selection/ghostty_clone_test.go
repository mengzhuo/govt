package selection

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func TestGhosttyScreenCloneSelectionFull(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 4})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4MNOP")
	sel := NewAt(term, Point{Row: 1, Col: 0})
	sel.ExtendAt(term, Point{Row: 2, Col: 3})
	_, cloned := CloneWithSelection(term, 1, 2, sel)
	if cloned == nil || cloned.TextTrim(term, false) != "2EFGH\n3IJK" {
		t.Fatalf("full = %v text=%q", cloned, cloned.TextTrim(term, false))
	}
}

func TestGhosttyScreenCloneSelectionCut(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 4})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4MNOP")
	sel := NewAt(term, Point{Row: 0, Col: 0})
	sel.ExtendAt(term, Point{Row: 3, Col: 3})
	clone, cloned := CloneWithSelection(term, 2, 3, sel)
	if cloned == nil || cloned.TextTrim(clone, false) != "3IJKL\n4MNO" {
		t.Fatalf("cut = %v text=%q", cloned, cloned.TextTrim(clone, false))
	}
}

func TestGhosttyScreenCloneSelectionNone(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 4})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4MNOP")
	sel := NewAt(term, Point{Row: 0, Col: 0})
	sel.ExtendAt(term, Point{Row: 1, Col: 2})
	_, cloned := CloneWithSelection(term, 2, 3, sel)
	if cloned != nil {
		t.Fatalf("none = %v", cloned)
	}
}
