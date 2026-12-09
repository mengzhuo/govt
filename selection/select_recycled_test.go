package selection

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func TestGhosttyScreenSelectRecycled(t *testing.T) {
	term := govt.New(govt.Options{Cols: 6, Rows: 5})
	term.WriteString("AAAAAAA")
	term.WriteString("\x1b[3;1H")
	term.Screen().CursorScrollRegionUp(2)
	term.WriteString("\x1b[3;1Hworld\x1b[4;1Hhello")
	sel := SelectLine(term, Point{Row: 2, Col: 0})
	if sel == nil || sel.TextTrim(term, false) != "world" {
		t.Fatalf("selection = %v", sel)
	}
}
