package selection

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func rectangleAt(term *govt.Terminal, a, b Point) *Selection {
	s := NewRect(term, a)
	s.ExtendAt(term, b)
	return s
}

const rectangleText = "Lorem ipsum dolor\r\nsit amet, consectetur\r\nadipiscing elit, sed do\r\neiusmod tempor incididunt\r\nut labore et dolore"

func TestGhosttySelectionStringRectangleBasic(t *testing.T) {
	term := govt.New(govt.Options{Cols: 30, Rows: 5})
	term.WriteString(rectangleText)
	sel := rectangleAt(term, Point{Row: 1, Col: 2}, Point{Row: 3, Col: 6})
	if got := sel.Text(term); got != "t ame\nipisc\nusmod" {
		t.Fatalf("basic = %q", got)
	}
}

func TestGhosttySelectionStringRectangleEOL(t *testing.T) {
	term := govt.New(govt.Options{Cols: 30, Rows: 5})
	term.WriteString(rectangleText)
	sel := rectangleAt(term, Point{Row: 0, Col: 12}, Point{Row: 4, Col: 26})
	want := "dolor\nnsectetur\nlit, sed do\nor incididunt\n dolore"
	if got := sel.Text(term); got != want {
		t.Fatalf("eol = %q", got)
	}
}

func TestGhosttySelectionStringRectangleComplex(t *testing.T) {
	term := govt.New(govt.Options{Cols: 30, Rows: 8})
	term.WriteString("Lorem ipsum dolor\r\nsit amet, consectetur\r\nadipiscing elit, sed do\r\neiusmod tempor incididunt\r\nut labore et dolore\r\n\r\nmagna aliqua. Ut enim\r\nad minim veniam, quis")
	sel := rectangleAt(term, Point{Row: 2, Col: 11}, Point{Row: 7, Col: 26})
	want := "elit, sed do\npor incididunt\nt dolore\n\na. Ut enim\nniam, quis"
	if got := sel.Text(term); got != want {
		t.Fatalf("complex = %q", got)
	}
}
