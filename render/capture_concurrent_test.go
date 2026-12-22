package render

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/mengzhuo/govt"
)

func TestCaptureConcurrentWithWrites(t *testing.T) {
	term := govt.New(govt.Options{Cols: 80, Rows: 24, MaxScrollback: 50})
	var stop atomic.Bool
	var wg sync.WaitGroup
	wg.Go(func() {
		for i := 0; !stop.Load(); i++ {
			term.WriteString("the quick brown fox\r\n")
			if i%20 == 0 {
				term.SetTitle("capture")
			}
		}
	})
	for range 200 {
		f := Capture(term)
		if f.Cols < 1 || f.Height < 1 || len(f.Rows) != f.Height {
			t.Fatalf("frame shape = %dx%d rows=%d", f.Cols, f.Height, len(f.Rows))
		}
		for y, row := range f.Rows {
			if len(row.Cells) != f.Cols {
				t.Fatalf("row %d width = %d, want %d", y, len(row.Cells), f.Cols)
			}
		}
	}
	stop.Store(true)
	wg.Wait()
}
