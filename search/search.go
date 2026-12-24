// Package search finds text in render frames and terminal history. It does
// not provide a search box or draw highlights.
package search

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf8"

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
	s := newRowSearcher(query, opt)
	var out []Match
	for y, row := range f.Rows {
		out = s.appendMatches(out, y, row)
	}
	return out
}

type rowRefSource interface {
	HistoryRowRef(row int) govt.RowView
}

type readViewAcquirer interface {
	AcquireReadView() *govt.ReadView
}

type rowIntoSource interface {
	HistoryRowInto(row int, dst []govt.Cell) (govt.RowView, []govt.Cell)
}

// FindTerminal searches all rows in terminal history. When t can provide a
// read view, the scan takes one read lease and decodes cold scrollback rows
// into a single reusable cell buffer.
func FindTerminal(t govt.HistoryReader, query string, opt Options) []Match {
	if t == nil || query == "" {
		return nil
	}
	if rv, ok := t.(readViewAcquirer); ok {
		v := rv.AcquireReadView()
		defer v.Release()
		t = v
	}
	s := newRowSearcher(query, opt)
	refs, hasRefs := t.(rowRefSource)
	into, hasInto := t.(rowIntoSource)
	var scratch []govt.Cell
	var out []Match
	for y := 0; y < t.HistoryLen(); y++ {
		var rv govt.RowView
		switch {
		case hasInto:
			rv, scratch = into.HistoryRowInto(y, scratch)
		case hasRefs:
			rv = refs.HistoryRowRef(y)
		default:
			rv = t.HistoryRow(y)
		}
		row := render.Row{ID: rv.ID, Wrapped: rv.Wrapped, Cells: rv.Cells}
		out = s.appendMatches(out, y, row)
	}
	return out
}

// rowSearcher holds the prepared query and a text buffer reused across rows.
type rowSearcher struct {
	needle []byte
	buf    []byte
	fold   bool
}

func newRowSearcher(query string, opt Options) *rowSearcher {
	s := &rowSearcher{fold: !opt.CaseSensitive}
	if s.fold {
		query = strings.ToLower(query)
	}
	s.needle = []byte(query)
	return s
}

func (s *rowSearcher) appendMatches(out []Match, y int, row render.Row) []Match {
	s.buf = appendRowText(s.buf[:0], row, s.fold)
	haystack := s.buf
	if len(haystack) == 0 || len(s.needle) == 0 {
		return out
	}
	for off := 0; off+len(s.needle) <= len(haystack); {
		i := bytes.Index(haystack[off:], s.needle)
		if i < 0 {
			break
		}
		start := off + i
		end := start + len(s.needle)
		if end > start {
			col, okCol := columnAt(row, start, s.fold)
			last, okLast := columnAt(row, end-1, s.fold)
			if okCol && okLast {
				out = append(out, Match{
					Row:   y,
					Col:   col,
					End:   last + 1,
					RowID: row.ID,
				})
			}
		}
		off = start + 1
	}
	return out
}

// appendRowText appends the searchable text of a row. When fold is set, each
// rune is lowercased before it is written.
func appendRowText(dst []byte, row render.Row, fold bool) []byte {
	for _, c := range row.Cells {
		if c.Cont {
			continue
		}
		if c.Rune == 0 {
			dst = append(dst, ' ')
			continue
		}
		dst = appendRuneFold(dst, c.Rune, fold)
		for _, r := range c.CombiningRunes() {
			dst = appendRuneFold(dst, r, fold)
		}
	}
	return dst
}

func appendRuneFold(dst []byte, r rune, fold bool) []byte {
	if fold {
		r = unicode.ToLower(r)
	}
	return utf8.AppendRune(dst, r)
}

// columnAt maps a byte offset in the row's searchable text (folded when fold
// is set) back to the source cell column. It recomputes the per-cell text
// lengths instead of allocating a column map for every row.
func columnAt(row render.Row, off int, fold bool) (int, bool) {
	for x, c := range row.Cells {
		if c.Cont {
			continue
		}
		n := cellTextLen(c, fold)
		if off < n {
			return x, true
		}
		off -= n
	}
	return 0, false
}

func cellTextLen(c govt.Cell, fold bool) int {
	if c.Rune == 0 {
		return 1
	}
	n := runeTextLen(c.Rune, fold)
	for _, r := range c.CombiningRunes() {
		n += runeTextLen(r, fold)
	}
	return n
}

func runeTextLen(r rune, fold bool) int {
	if fold {
		r = unicode.ToLower(r)
	}
	if n := utf8.RuneLen(r); n > 0 {
		return n
	}
	return utf8.RuneLen(utf8.RuneError)
}
