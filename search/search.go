// Package search finds text in render frames and terminal history. It does
// not provide a search box or draw highlights.
package search

import (
	"strings"

	"github.com/mengzhuo/govt"
	"github.com/mengzhuo/govt/render"
)

// Options controls text matching.
type Options struct {
	CaseSensitive bool
}

// Match is one text occurrence in a row.
type Match struct {
	Row   int
	Col   int
	End   int
	RowID uint64
}

// FindFrame searches a render frame.
func FindFrame(f render.Frame, query string, opt Options) []Match {
	if query == "" {
		return nil
	}
	var out []Match
	for y, row := range f.Rows {
		out = append(out, findRow(y, row, query, opt)...)
	}
	return out
}

// FindTerminal searches all rows in terminal history.
func FindTerminal(t govt.HistoryReader, query string, opt Options) []Match {
	if t == nil || query == "" {
		return nil
	}
	var out []Match
	for y := 0; y < t.HistoryLen(); y++ {
		rv := t.HistoryRow(y)
		row := render.Row{ID: rv.ID, Wrapped: rv.Wrapped, Cells: rv.Cells}
		out = append(out, findRow(y, row, query, opt)...)
	}
	return out
}

func findRow(y int, row render.Row, query string, opt Options) []Match {
	text, cols := rowText(row)
	if text == "" {
		return nil
	}
	haystack, needle := text, query
	if !opt.CaseSensitive {
		haystack, needle = strings.ToLower(haystack), strings.ToLower(needle)
	}
	if needle == "" {
		return nil
	}
	var out []Match
	for off := 0; off+len(needle) <= len(haystack); {
		i := strings.Index(haystack[off:], needle)
		if i < 0 {
			break
		}
		start := off + i
		end := start + len(needle)
		if start < len(cols) && end > start {
			out = append(out, Match{
				Row:   y,
				Col:   cols[start],
				End:   cols[end-1] + 1,
				RowID: row.ID,
			})
		}
		off = start + 1
	}
	return out
}

func rowText(row render.Row) (string, []int) {
	var b strings.Builder
	b.Grow(len(row.Cells))
	cols := make([]int, 0, len(row.Cells))
	for x, c := range row.Cells {
		if c.Cont {
			continue
		}
		start := b.Len()
		if c.Rune == 0 {
			b.WriteByte(' ')
		} else {
			b.WriteRune(c.Rune)
			for _, r := range c.CombiningRunes() {
				b.WriteRune(r)
			}
		}
		n := b.Len() - start
		for i := 0; i < n; i++ {
			cols = append(cols, x)
		}
	}
	return b.String(), cols
}
