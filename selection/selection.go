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

// Selection is an anchor and cursor with a granularity.
type Selection struct {
	anchor, cursor Point
	kind           Kind
}

// New starts a cell selection at anchor.
func New(anchor Point) *Selection {
	return &Selection{anchor: anchor, cursor: anchor, kind: Cell}
}

// Extend moves the cursor while keeping the anchor.
func (s *Selection) Extend(p Point) {
	if s == nil {
		return
	}
	s.cursor = p
	s.kind = Cell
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
	return s
}

// Text returns the selected text. Rows are separated by newlines; trailing
// blanks are removed from each row.
func (s *Selection) Text(term govt.HistoryReader) string {
	if term == nil || s == nil {
		return ""
	}
	r := s.Range()
	if r.Start.Row < 0 || r.Start.Row >= term.HistoryLen() {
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
