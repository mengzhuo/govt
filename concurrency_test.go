package govt

import (
	"sync"
	"sync/atomic"
	"testing"
)

var concurrencySink atomic.Uint64

// TestTerminalConcurrentWriteAndRead exercises the shared Terminal/Screen
// lock from writers, readers, setters and borrowed-row callbacks at once.
func TestTerminalConcurrentWriteAndRead(t *testing.T) {
	const (
		cols, rows = 80, 24
		writers    = 4
		writesEach = 500
	)
	const chunk = "0123456789abcdef"
	term := New(Options{Cols: cols, Rows: rows, MaxScrollback: 400})
	scr := term.Screen()
	start := make(chan struct{})
	stop := make(chan struct{})
	var readers sync.WaitGroup
	for r := range 4 {
		readers.Go(func() {
			<-start
			var n uint64
			for i := 0; ; i++ {
				select {
				case <-stop:
					concurrencySink.Add(n)
					return
				default:
				}
				c, rr := term.Size()
				n += uint64(c + rr)
				n += term.Revision()
				n += uint64(term.HistoryLen())
				n += uint64(term.Cell(i%cols, (i+r)%rows).Rune)
				n += uint64(scr.Cell(i%cols, (i+r)%rows).Rune)
				n += uint64(scr.Cursor().X)
				_ = scr.Line(i % rows)
				_ = term.Screen().Line(i % rows)
				_ = term.PlainText()
				_ = term.Title()
				_ = term.Hyperlinks()
				n += uint64(len(term.HistoryRowText(i % term.HistoryLen())))
				term.WithHistoryRow(i%term.HistoryLen(), func(rv RowView) {
					n += uint64(len(rv.Cells) + int(rv.Cell(0).Rune))
				})
			}
		})
	}
	var writersWG sync.WaitGroup
	for g := range writers {
		writersWG.Go(func() {
			<-start
			for i := range writesEach {
				if _, err := term.WriteString(chunk); err != nil {
					t.Errorf("writer %d: %v", g, err)
					return
				}
				if i%50 == 0 {
					term.SetTitle(chunk)
					term.SetColorScheme(ColorSchemeLight)
					term.SetPaletteColor(i%256, RGBColor(1, 2, 3))
					term.SetVisible(i%2 == 0)
				}
			}
		})
	}
	close(start)
	writersWG.Wait()
	close(stop)
	readers.Wait()
	if c, r := term.Size(); c != cols || r != rows {
		t.Fatalf("size = %dx%d", c, r)
	}
	wantRunes := writers * writesEach * len(chunk)
	gotRunes := 0
	for y := 0; y < term.HistoryLen(); y++ {
		row := term.HistoryRow(y)
		for _, c := range row.Cells {
			if c.Rune != 0 {
				gotRunes++
			}
		}
	}
	if gotRunes != wantRunes {
		t.Fatalf("stored runes = %d, want %d", gotRunes, wantRunes)
	}
}

func TestTerminalWithReadViewConsistentAcrossResize(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24, MaxScrollback: 20})
	var wg sync.WaitGroup
	var stop atomic.Bool
	wg.Go(func() {
		for i := 0; i < 500 && !stop.Load(); i++ {
			term.WriteString("0123456789abcdef")
			if i%10 == 0 {
				term.Resize(40+i%80, 8+i%24)
			}
		}
		stop.Store(true)
	})
	for range 8 {
		wg.Go(func() {
			for !stop.Load() {
				term.WithReadView(func(v ReadView) {
					cols, rows := v.Size()
					if rows < 1 || v.HistoryLen() < rows {
						t.Errorf("invalid read view: cols=%d rows=%d history=%d", cols, rows, v.HistoryLen())
						return
					}
					for row := v.HistoryLen() - rows; row < v.HistoryLen(); row++ {
						if got := len(v.HistoryRow(row).Cells); got != cols {
							t.Errorf("row width = %d, want %d", got, cols)
							return
						}
						if got := len(v.HistoryRowRef(row).Cells); got != cols {
							t.Errorf("ref row width = %d, want %d", got, cols)
							return
						}
					}
					_ = v.Viewport()
					_ = v.Cursor()
					_ = v.Title()
					_ = v.PaletteRef()
					_ = v.PaletteSnapshot()
					_ = v.Hyperlinks()
				})
			}
		})
	}
	wg.Wait()
	term.WithReadView(nil)
}

// TestTerminalConcurrentResize mixes reflow with reads, direct Screen calls
// and writes; it would deadlock or panic if a locked path re-entered a wrapper.
func TestTerminalConcurrentResize(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24, MaxScrollback: 100})
	var wg sync.WaitGroup
	wg.Go(func() {
		for i := range 400 {
			term.WriteString("0123456789abcdef")
			if i%20 == 0 {
				term.SetTitle("resize")
			}
		}
	})
	wg.Go(func() {
		scr := term.Screen()
		for i := range 200 {
			term.Resize(32+i%96, 8+i%32)
			_ = scr.Line(0)
			_ = scr.Cursor()
			_, _, _, _ = scr.Margins()
			_ = term.PlainText()
			_ = term.Viewport()
		}
	})
	wg.Wait()
	if c, r := term.Size(); c < 32 || c > 127 || r < 8 || r > 39 {
		t.Fatalf("final size = %dx%d", c, r)
	}
}

// TestTerminalConcurrentCopyCursor checks cross-terminal lock ordering in both
// directions and the same-terminal special case.
func TestTerminalConcurrentCopyCursor(t *testing.T) {
	a := New(Options{Cols: 40, Rows: 10})
	b := New(Options{Cols: 40, Rows: 10})
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 500 {
			a.CopyCursorFrom(b)
			a.CopyCursorFromHyperlink(b, false)
		}
	})
	wg.Go(func() {
		for range 500 {
			b.CopyCursorFrom(a)
			b.CopyCursorFromHyperlink(a, true)
		}
	})
	wg.Go(func() {
		for range 500 {
			a.WriteString("abc")
		}
	})
	wg.Go(func() {
		for range 500 {
			b.WriteString("xyz")
		}
	})
	wg.Wait()
	a.CopyCursorFrom(a)
	a.CopyCursorFromHyperlink(a, true)
}
