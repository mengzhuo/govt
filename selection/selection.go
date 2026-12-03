// Package selection models text selection over terminal history and extracts
// selected text. It does not capture mouse events or copy to a clipboard.
package selection

import (
	"strings"
	"unicode"

	"github.com/mengzhuo/govt"
)

// Kind is the selection granularity.
type Kind uint8

const (
	Cell Kind = iota
	Word
	Line
)

// Point is a zero-based history row and column.
type Point struct {
	Row, Col int
}

// Range is a normalized selection range; Start is before or equal to End.
type Range struct {
	Start, End Point
}

// Selection is an anchor and cursor with a granularity. Selections created
// with NewAt, SelectWord or SelectLine also bind their endpoints to logical
// row IDs and the terminal revision, so new output and scrolling do not
// retarget the selection.
type Selection struct {
	anchor, cursor Point
	kind           Kind
	revision       uint64
	anchorID       uint64
	cursorID       uint64
	anchorOff      int
	cursorOff      int
}

// New starts an unbound cell selection at anchor.
func New(anchor Point) *Selection {
	return &Selection{anchor: anchor, cursor: anchor, kind: Cell}
}

// NewAt starts a cell selection bound to the logical row IDs in term.
func NewAt(term govt.HistoryReader, anchor Point) *Selection {
	s := New(anchor)
	s.bind(term)
	return s
}

// Extend moves the cursor while keeping the anchor.
func (s *Selection) Extend(p Point) {
	if s == nil {
		return
	}
	s.cursor = p
	s.kind = Cell
	s.cursorID = 0
	s.revision = 0
}

// ExtendAt moves the cursor and rebinds the cursor endpoint to term.
func (s *Selection) ExtendAt(term govt.HistoryReader, p Point) {
	if s == nil {
		return
	}
	s.cursor = p
	s.kind = Cell
	if term != nil {
		s.bind(term)
	}
}

// Revision returns the terminal revision captured when the selection was
// bound. Zero means the selection is unbound.
func (s *Selection) Revision() uint64 {
	if s == nil {
		return 0
	}
	return s.revision
}

// Stale reports whether term has advanced past the bound revision.
func (s *Selection) Stale(term govt.HistoryReader) bool {
	if s == nil || term == nil || s.revision == 0 {
		return false
	}
	return term.Revision() != s.revision
}

// Resolve maps a bound selection back to current history row indexes. It
// returns false when a bound logical row no longer exists.
func (s *Selection) Resolve(term govt.HistoryReader) (Range, bool) {
	if s == nil || term == nil {
		return Range{}, false
	}
	a, c := s.anchor, s.cursor
	var ok bool
	if s.anchorID != 0 {
		a.Row, a.Col, ok = resolveOffset(term, s.anchorID, s.anchorOff)
		if !ok {
			return Range{}, false
		}
	}
	if s.cursorID != 0 {
		c.Row, c.Col, ok = resolveOffset(term, s.cursorID, s.cursorOff)
		if !ok {
			return Range{}, false
		}
	}
	return normalize(a, c), true
}

func (s *Selection) bind(term govt.HistoryReader) {
	if term == nil {
		return
	}
	s.revision = term.Revision()
	if id := term.RowID(s.anchor.Row); id != 0 {
		if off, ok := logicalOffset(term, s.anchor.Row, s.anchor.Col, id); ok {
			s.anchorID, s.anchorOff = id, off
		}
	}
	if id := term.RowID(s.cursor.Row); id != 0 {
		if off, ok := logicalOffset(term, s.cursor.Row, s.cursor.Col, id); ok {
			s.cursorID, s.cursorOff = id, off
		}
	}
}

func logicalOffset(term govt.HistoryReader, row, col int, id uint64) (int, bool) {
	start := row
	for start > 0 && term.RowID(start-1) == id {
		start--
	}
	if col < 0 || col > len(term.HistoryRow(row).Cells) {
		return 0, false
	}
	off := col
	for r := start; r < row; r++ {
		off += len(term.HistoryRow(r).Cells)
	}
	return off, true
}

func resolveOffset(term govt.HistoryReader, id uint64, off int) (int, int, bool) {
	start := -1
	for i := 0; i < term.HistoryLen(); i++ {
		if term.RowID(i) == id {
			start = i
			break
		}
	}
	if start < 0 {
		return 0, 0, false
	}
	for r := start; r < term.HistoryLen() && term.RowID(r) == id; r++ {
		n := len(term.HistoryRow(r).Cells)
		if off < n {
			return r, off, true
		}
		off -= n
	}
	return 0, 0, false
}

// Range returns the normalized cell range.
func (s *Selection) Range() Range {
	if s == nil {
		return Range{}
	}
	return normalize(s.anchor, s.cursor)
}

// Kind returns the selection granularity.
func (s *Selection) Kind() Kind {
	if s == nil {
		return Cell
	}
	return s.kind
}

// SelectWord selects the word containing p, or the cell under p when it is
// blank or punctuation.
func SelectWord(term govt.HistoryReader, p Point) *Selection {
	s := &Selection{anchor: p, cursor: p, kind: Word}
	if term == nil {
		return s
	}
	r := term.HistoryRow(p.Row)
	if p.Col < 0 || p.Col >= len(r.Cells) {
		return s
	}
	if r.Cells[p.Col].Cont && p.Col > 0 {
		p.Col--
	}
	if !isWordRune(cellRune(r.Cells[p.Col])) {
		return s
	}
	start, end := p.Col, p.Col
	for start > 0 {
		n := start - 1
		if r.Cells[n].Cont && n > 0 {
			n--
		}
		if !isWordRune(cellRune(r.Cells[n])) {
			break
		}
		start = n
	}
	for end+1 < len(r.Cells) {
		n := end + 1
		if r.Cells[n].Cont {
			n++
			if n >= len(r.Cells) {
				break
			}
		}
		if !isWordRune(cellRune(r.Cells[n])) {
			break
		}
		end = n
	}
	s.anchor = Point{Row: p.Row, Col: start}
	s.cursor = Point{Row: p.Row, Col: end}
	s.bind(term)
	return s
}

// SelectLine selects the whole visible row containing p.
func SelectLine(term govt.HistoryReader, p Point) *Selection {
	s := &Selection{anchor: Point{Row: p.Row, Col: 0}, cursor: Point{Row: p.Row, Col: 0}, kind: Line}
	if term == nil {
		return s
	}
	r := term.HistoryRow(p.Row)
	if len(r.Cells) > 0 {
		s.cursor.Col = len(r.Cells) - 1
	}
	s.bind(term)
	return s
}

// Text returns the selected text. Rows are separated by newlines; trailing
// blanks are removed from each row.
func (s *Selection) Text(term govt.HistoryReader) string {
	if term == nil || s == nil {
		return ""
	}
	r, ok := s.Resolve(term)
	if !ok || r.Start.Row < 0 || r.Start.Row >= term.HistoryLen() {
		return ""
	}
	var lines []string
	for row := r.Start.Row; row <= r.End.Row; row++ {
		rv := term.HistoryRow(row)
		if len(rv.Cells) == 0 {
			lines = append(lines, "")
			continue
		}
		start, end := 0, len(rv.Cells)-1
		if row == r.Start.Row {
			start = r.Start.Col
		}
		if row == r.End.Row {
			end = r.End.Col
		}
		if start < 0 {
			start = 0
		}
		if end >= len(rv.Cells) {
			end = len(rv.Cells) - 1
		}
		var b strings.Builder
		for col := start; col <= end; col++ {
			c := rv.Cells[col]
			if c.Cont {
				continue
			}
			if c.Rune == 0 {
				b.WriteByte(' ')
				continue
			}
			b.WriteRune(c.Rune)
			for _, cw := range c.Combining {
				b.WriteRune(cw)
			}
		}
		line := b.String()
		if s.kind == Line || (r.Start.Row != r.End.Row && row != r.End.Row) {
			line = strings.TrimRight(line, " ")
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func normalize(a, b Point) Range {
	if a.Row > b.Row || (a.Row == b.Row && a.Col > b.Col) {
		a, b = b, a
	}
	return Range{Start: a, End: b}
}

func cellRune(c govt.Cell) rune {
	if c.Rune == 0 {
		return ' '
	}
	return c.Rune
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r)
}
