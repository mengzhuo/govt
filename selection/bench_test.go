package selection

import (
	"fmt"
	"testing"

	"github.com/mengzhuo/govt"
)

func benchBlankTailTerminal() *govt.Terminal {
	term := govt.New(govt.Options{Cols: 80, Rows: 24, MaxScrollback: 2000})
	term.WriteString("hello")
	return term
}

func benchHistoryTerminal() *govt.Terminal {
	term := govt.New(govt.Options{Cols: 80, Rows: 24, MaxScrollback: 2000})
	for i := 0; i < 500; i++ {
		term.WriteString(fmt.Sprintf("row %04d: the quick brown fox jumps over the lazy dog\r\n", i))
	}
	return term
}

func BenchmarkTextBlankTail(b *testing.B) {
	term := benchBlankTailTerminal()
	sel := NewAt(term, Point{Row: 0, Col: 0})
	sel.ExtendAt(term, Point{Row: 0, Col: 4})
	b.ReportAllocs()
	for b.Loop() {
		_ = sel.Text(term)
	}
}

func BenchmarkTextHistoryRange(b *testing.B) {
	term := benchHistoryTerminal()
	sel := NewAt(term, Point{Row: 0, Col: 0})
	sel.ExtendAt(term, Point{Row: 100, Col: 75})
	b.ReportAllocs()
	for b.Loop() {
		_ = sel.Text(term)
	}
}

func BenchmarkAdjust(b *testing.B) {
	term := benchHistoryTerminal()
	sel := NewAt(term, Point{Row: 100, Col: 10})
	b.ReportAllocs()
	for b.Loop() {
		sel.Adjust(term, DirectionDown)
		sel.Adjust(term, DirectionUp)
	}
}
