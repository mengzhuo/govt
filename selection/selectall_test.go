package selection

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func TestGhosttyScreenSelectAll(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 10})
	term.WriteString("ABC  DEF\r\n 123\r\n456")
	sel := SelectAll(term)
	if sel == nil {
		t.Fatal("nil selection")
	}
	start, end, ok := selectionPoints(sel, term)
	if !ok || start != (Point{0, 0}) || end != (Point{2, 2}) {
		t.Fatalf("selection = %+v %+v %v", start, end, ok)
	}
	term.WriteString("\r\nFOO\r\n BAR\r\n BAZ\r\n QWERTY\r\n 12345678")
	sel = SelectAll(term)
	start, end, ok = selectionPoints(sel, term)
	if !ok || start != (Point{0, 0}) || end != (Point{7, 8}) {
		t.Fatalf("second = %+v %+v %v", start, end, ok)
	}
}

func TestGhosttyScreenSelectAllEmpty(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 3})
	if SelectAll(term) != nil {
		t.Fatal("empty selectAll")
	}
}
