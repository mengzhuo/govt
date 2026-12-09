package selection

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func TestGhosttyScreenSelectLineScrollback(t *testing.T) {
	term := govt.New(govt.Options{Cols: 2, Rows: 3, MaxScrollback: 5})
	term.WriteString("1A\r\n2B\r\n3C\r\n4D\r\n5E")
	if got := SelectLine(term, Point{Row: 2, Col: 0}); got == nil || got.TextTrim(term, false) != "3C" {
		t.Fatalf("first = %v", got)
	}
	if got := SelectLine(term, Point{Row: 4, Col: 0}); got == nil || got.TextTrim(term, false) != "5E" {
		t.Fatalf("last = %v", got)
	}
}
