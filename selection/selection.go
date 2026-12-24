// Package selection models text selection over terminal history and extracts
// selected text. It does not capture mouse events or copy to a clipboard.
package selection

import (
	"unicode"
	"unicode/utf8"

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
	revision       uint64
	anchorID       uint64
	cursorID       uint64
	anchorOff      int
	cursorOff      int
	kind           Kind
	rectangle      bool
}

// Screen is the coordinate source used by selection adjustments.
type Screen interface {
	govt.HistoryReader
	Size() (cols, rows int)
}

// Direction is a cursor adjustment direction.
type Direction uint8

const (
	DirectionRight Direction = iota
	DirectionLeft
	DirectionUp
	DirectionDown
	DirectionHome
	DirectionEnd
	DirectionBeginningOfLine
	DirectionEndOfLine
)

// Order describes the orientation of a selection.
type Order uint8

const (
	OrderForward Order = iota
	OrderReverse
	OrderMirroredForward
	OrderMirroredReverse
)

// NewRect starts a rectangle selection.
func NewRect(term govt.HistoryReader, anchor Point) *Selection {
	s := NewAt(term, anchor)
	s.rectangle = true
	return s
}

// Rectangle reports whether this is a rectangle selection.
func (s *Selection) Rectangle() bool { return s != nil && s.rectangle }

// SetRectangle changes the selection shape.
func (s *Selection) SetRectangle(rect bool) {
	if s != nil {
		s.rectangle = rect
	}
}

func (s *Selection) resolvedPoints(term govt.HistoryReader) (Point, Point, bool) {
	a, c := s.anchor, s.cursor
	if s.anchorID != 0 {
		row, col, ok := resolveOffset(term, s.anchorID, s.anchorOff)
		if !ok {
			return Point{}, Point{}, false
		}
		a.Row, a.Col = row, col
	}
	if s.cursorID != 0 {
		row, col, ok := resolveOffset(term, s.cursorID, s.cursorOff)
		if !ok {
			return Point{}, Point{}, false
		}
		c.Row, c.Col = row, col
	}
	return a, c, true
}

func (s *Selection) rebind(term Screen) {
	if s == nil || term == nil {
		return
	}
	s.bind(term)
}

// Adjust moves the cursor endpoint in dir.
func (s *Selection) Adjust(term Screen, dir Direction) {
	if s == nil || term == nil {
		return
	}
	term, release := scopedScreen(term)
	defer release()
	a, c, ok := s.resolvedPoints(term)
	if !ok {
		return
	}
	cols, _ := term.Size()
	last := lastContentRow(term)
	switch dir {
	case DirectionRight:
		if c.Col < lineEnd(term, c.Row) {
			c.Col++
		} else if c.Row < last {
			c.Row++
			c.Col = 0
		}
	case DirectionLeft:
		if c.Col > 0 {
			c.Col--
			for c.Col > 0 && isBlankCell(term, c.Row, c.Col) {
				c.Col--
			}
		} else if c.Row > 0 {
			c.Row--
			c.Col = lineEnd(term, c.Row)
		}
	case DirectionUp:
		if c.Row > 0 {
			c.Row--
		} else {
			c.Col = 0
		}
	case DirectionDown:
		if c.Row < last {
			c.Row++
		} else {
			c.Row = last
			c.Col = cols - 1
		}
	case DirectionHome:
		c = Point{}
	case DirectionEnd:
		c = Point{Row: last, Col: cols - 1}
	case DirectionBeginningOfLine:
		c.Col = 0
	case DirectionEndOfLine:
		c.Col = cols - 1
	}
	s.anchor, s.cursor = a, c
	s.rebind(term)
}

// Order returns the selection orientation.
func (s *Selection) Order(term govt.HistoryReader) Order {
	if s == nil || term == nil {
		return OrderForward
	}
	a, c, ok := s.resolvedPoints(term)
	if !ok {
		return OrderForward
	}
	if s.rectangle {
		switch {
		case a.Row > c.Row && a.Col >= c.Col:
			return OrderReverse
		case a.Row >= c.Row && a.Col > c.Col:
			return OrderReverse
		case a.Row > c.Row && a.Col < c.Col:
			return OrderMirroredReverse
		case a.Row < c.Row && a.Col > c.Col:
			return OrderMirroredForward
		}
		return OrderForward
	}
	if a.Row < c.Row || (a.Row == c.Row && a.Col <= c.Col) {
		return OrderForward
	}
	return OrderReverse
}

// Ordered returns a selection expressed in the requested orientation.
func (s *Selection) Ordered(term govt.HistoryReader, order Order) *Selection {
	if s == nil {
		return nil
	}
	a, c, ok := s.resolvedPoints(term)
	if !ok {
		return nil
	}
	var start, end Point
	switch order {
	case OrderReverse, OrderMirroredReverse:
		if s.rectangle {
			end, start = s.TopLeft(term), s.BottomRight(term)
		} else {
			if a.Row < c.Row || (a.Row == c.Row && a.Col <= c.Col) {
				start, end = c, a
			} else {
				start, end = a, c
			}
		}
	default:
		if s.rectangle {
			start, end = s.TopLeft(term), s.BottomRight(term)
		} else if a.Row < c.Row || (a.Row == c.Row && a.Col <= c.Col) {
			start, end = a, c
		} else {
			start, end = c, a
		}
	}
	return &Selection{anchor: start, cursor: end, kind: s.kind, rectangle: s.rectangle}
}

// TopLeft returns the top-left point of the selection.
func (s *Selection) TopLeft(term govt.HistoryReader) Point {
	a, c, ok := s.resolvedPoints(term)
	if !ok {
		return Point{}
	}
	switch s.Order(term) {
	case OrderReverse:
		return c
	case OrderMirroredForward:
		a.Col = min(c.Col, s.colsFor(term))
		return a
	case OrderMirroredReverse:
		c.Col = min(a.Col, s.colsFor(term))
		return c
	default:
		return a
	}
}

// BottomRight returns the bottom-right point of the selection.
func (s *Selection) BottomRight(term govt.HistoryReader) Point {
	a, c, ok := s.resolvedPoints(term)
	if !ok {
		return Point{}
	}
	switch s.Order(term) {
	case OrderReverse:
		return a
	case OrderMirroredForward:
		c.Col = min(a.Col, s.colsFor(term))
		return c
	case OrderMirroredReverse:
		a.Col = min(c.Col, s.colsFor(term))
		return a
	default:
		return c
	}
}

func (s *Selection) colsFor(term govt.HistoryReader) int {
	if t, ok := term.(interface{ Size() (int, int) }); ok {
		c, _ := t.Size()
		return c - 1
	}
	return 0
}

// Contains reports whether p is inside the selection.
func (s *Selection) Contains(term govt.HistoryReader, p Point) bool {
	if s == nil || term == nil {
		return false
	}
	a, c, ok := s.resolvedPoints(term)
	if !ok {
		return false
	}
	if s.rectangle {
		minX, maxX := min(a.Col, c.Col), max(a.Col, c.Col)
		minY, maxY := min(a.Row, c.Row), max(a.Row, c.Row)
		return p.Col >= minX && p.Col <= maxX && p.Row >= minY && p.Row <= maxY
	}
	if a.Row > c.Row || (a.Row == c.Row && a.Col > c.Col) {
		a, c = c, a
	}
	switch {
	case p.Row < a.Row || p.Row > c.Row:
		return false
	case a.Row == c.Row:
		return p.Col >= a.Col && p.Col <= c.Col
	case p.Row == a.Row:
		return p.Col >= a.Col
	case p.Row == c.Row:
		return p.Col <= c.Col
	default:
		return true
	}
}

// ContainedRow returns the part of the selection on the row containing p, or
// nil when that row is not selected.
func (s *Selection) ContainedRow(term govt.HistoryReader, p Point) *Selection {
	if s == nil || term == nil {
		return nil
	}
	a, c, ok := s.resolvedPoints(term)
	if !ok {
		return nil
	}
	cols := s.colsFor(term)
	if s.rectangle {
		minX, maxX := min(a.Col, c.Col), max(a.Col, c.Col)
		minY, maxY := min(a.Row, c.Row), max(a.Row, c.Row)
		if p.Row < minY || p.Row > maxY {
			return nil
		}
		return &Selection{anchor: Point{Row: p.Row, Col: minX}, cursor: Point{Row: p.Row, Col: maxX}, kind: Cell, rectangle: true}
	}
	if a.Row > c.Row || (a.Row == c.Row && a.Col > c.Col) {
		a, c = c, a
	}
	if p.Row < a.Row || p.Row > c.Row {
		return nil
	}
	start, end := 0, cols
	if p.Row == a.Row {
		start = a.Col
	}
	if p.Row == c.Row {
		end = c.Col
	}
	return &Selection{anchor: Point{Row: p.Row, Col: start}, cursor: Point{Row: p.Row, Col: end}, kind: Cell}
}

func lineEnd(term govt.HistoryReader, row int) int {
	cells := rowCells(term, row)
	for i := len(cells) - 1; i >= 0; i-- {
		if !cells[i].IsBlank() {
			return i
		}
	}
	return 0
}

func isBlankCell(term govt.HistoryReader, row, col int) bool {
	cells := rowCells(term, row)
	if col < 0 || col >= len(cells) {
		return true
	}
	return cells[col].IsBlank()
}

func lastContentRow(term govt.HistoryReader) int {
	for row := term.HistoryLen() - 1; row >= 0; row-- {
		for _, c := range rowCells(term, row) {
			if !c.Cont && c.Rune != 0 {
				return row
			}
		}
	}
	return 0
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
	if col < 0 || col > rowLen(term, row) {
		return 0, false
	}
	off := col
	for r := start; r < row; r++ {
		off += rowLen(term, r)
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
		n := rowLen(term, r)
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
type wordToken struct {
	row, start, end int
	word, space     bool
}

func SelectWord(term govt.HistoryReader, p Point) *Selection {
	return SelectWordWithBoundary(term, p, nil)
}

// SelectWordWithBoundary selects a word containing p, honoring soft wraps.
// boundary replaces the default boundary rune set when non-nil.
func SelectWordWithBoundary(term govt.HistoryReader, p Point, boundary []rune) *Selection {
	s := &Selection{anchor: p, cursor: p, kind: Word}
	if term == nil {
		return s
	}
	term, release := scopedHistory(term)
	defer release()
	startRow, endRow := p.Row, p.Row
	for startRow > 0 && rowWrapped(term, startRow-1) {
		startRow--
	}
	for endRow+1 < term.HistoryLen() && rowWrapped(term, endRow) {
		endRow++
	}
	capHint := (endRow - startRow + 1) * s.colsFor(term)
	if capHint < 0 {
		capHint = 0
	}
	tokens := buildWordTokens(term, startRow, endRow, boundary, capHint)
	idx := wordTokenIndex(tokens, p.Row, p.Col)
	if idx < 0 {
		return s
	}
	first, last := extendWordTokens(tokens, idx)
	s.anchor = Point{Row: tokens[first].row, Col: tokens[first].start}
	s.cursor = Point{Row: tokens[last].row, Col: tokens[last].end}
	s.bind(term)
	return s
}

func buildWordTokens(term govt.HistoryReader, startRow, endRow int, boundary []rune, capHint int) []wordToken {
	tokens := make([]wordToken, 0, capHint)
	for row := startRow; row <= endRow; row++ {
		cells := rowCells(term, row)
		for col := 0; col < len(cells); col++ {
			if cells[col].Cont {
				continue
			}
			width := 1
			if cells[col].Wide && col+1 < len(cells) {
				width = 2
			}
			run := cellRune(cells[col])
			space := run == ' ' || run == '\t' || run == 0
			word := !space && !wordBoundary(run, boundary)
			tokens = append(tokens, wordToken{row: row, start: col, end: col + width - 1, word: word, space: space})
		}
	}
	return tokens
}

func wordTokenIndex(tokens []wordToken, row, col int) int {
	for i, tok := range tokens {
		if tok.row == row && col >= tok.start && col <= tok.end {
			return i
		}
	}
	return -1
}

func extendWordTokens(tokens []wordToken, idx int) (first, last int) {
	first, last = idx, idx
	switch {
	case tokens[idx].space:
		for first > 0 && tokens[first-1].space {
			first--
		}
		for last+1 < len(tokens) && tokens[last+1].space {
			last++
		}
	case tokens[idx].word:
		for first > 0 && tokens[first-1].word {
			first--
		}
		for last+1 < len(tokens) && tokens[last+1].word {
			last++
		}
	}
	return first, last
}
func wordBoundary(r rune, custom []rune) bool {
	if custom != nil {
		for _, b := range custom {
			if r == b {
				return true
			}
		}
		return false
	}
	return !isWordRune(r)
}

// SelectLineBoundary selects the contiguous semantic run around p. It
// returns nil for unwritten cells.
func SelectLineBoundary(term govt.HistoryReader, p Point) *Selection {
	term, release := scopedHistory(term)
	defer release()
	row := rowCells(term, p.Row)
	if p.Col < 0 || p.Col >= len(row) || row[p.Col].Rune == 0 {
		return nil
	}
	startRow, endRow := p.Row, p.Row
	for startRow > 0 && rowWrapped(term, startRow-1) {
		startRow--
	}
	for endRow+1 < term.HistoryLen() && rowWrapped(term, endRow) {
		endRow++
	}
	sem := row[p.Col].Semantic
	start, end := p, p
	for {
		var prev Point
		ok := false
		if start.Col > 0 {
			prev = Point{Row: start.Row, Col: start.Col - 1}
			ok = true
		} else if start.Row > startRow {
			prevCells := rowCells(term, start.Row-1)
			prev = Point{Row: start.Row - 1, Col: len(prevCells) - 1}
			ok = true
		}
		if !ok {
			break
		}
		c := rowCells(term, prev.Row)[prev.Col]
		if c.Rune == 0 || c.Semantic != sem {
			break
		}
		start = prev
	}
	for {
		cells := rowCells(term, end.Row)
		var next Point
		ok := false
		if end.Col+1 < len(cells) {
			next = Point{Row: end.Row, Col: end.Col + 1}
			ok = true
		} else if end.Row < endRow {
			next = Point{Row: end.Row + 1, Col: 0}
			ok = true
		}
		if !ok {
			break
		}
		c := rowCells(term, next.Row)[next.Col]
		if c.Rune == 0 || c.Semantic != sem {
			break
		}
		end = next
	}
	for {
		c := rowCells(term, end.Row)[end.Col]
		if end == start || c.Rune != ' ' {
			break
		}
		if end.Col > 0 {
			end.Col--
		} else if end.Row > start.Row {
			end.Row--
			end.Col = rowLen(term, end.Row) - 1
		} else {
			break
		}
	}
	s := NewAt(term, start)
	s.ExtendAt(term, end)
	return s
}

// SelectAll selects from the first cell to the last written cell.
func SelectAll(term Screen) *Selection {
	if term == nil {
		return nil
	}
	term, release := scopedScreen(term)
	defer release()
	cols, rows := term.Size()
	lastRow, lastCol := -1, 0
	for y := 0; y < rows; y++ {
		cells := rowCells(term, y)
		for x := 0; x < cols && x < len(cells); x++ {
			if !cells[x].IsBlank() {
				lastRow, lastCol = y, x
			}
		}
	}
	if lastRow < 0 {
		return nil
	}
	s := NewAt(term, Point{Row: 0, Col: 0})
	s.cursor = Point{Row: lastRow, Col: lastCol}
	s.cursorOff = lastCol
	s.cursorID = term.RowID(lastRow)
	return s
}

// SelectLine selects the whole logical line containing p, spanning soft
// wraps, with leading and trailing whitespace trimmed.
func SelectLine(term govt.HistoryReader, p Point) *Selection {
	return SelectLineWithWhitespace(term, p, true)
}

// SelectLineWithWhitespace selects a logical line; trim controls whether
// leading/trailing blank cells are removed.
func SelectLineWithWhitespace(term govt.HistoryReader, p Point, trim bool) *Selection {
	s := &Selection{anchor: p, cursor: p, kind: Line}
	if term == nil {
		return s
	}
	term, release := scopedHistory(term)
	defer release()
	startRow, endRow := p.Row, p.Row
	for startRow > 0 && rowWrapped(term, startRow-1) {
		startRow--
	}
	for endRow+1 < term.HistoryLen() && rowWrapped(term, endRow) {
		endRow++
	}
	start, end := Point{Row: startRow, Col: 0}, Point{Row: endRow, Col: max(0, s.colsFor(term))}
	if trim {
		first, last := Point{}, Point{}
		found := false
		for row := startRow; row <= endRow; row++ {
			cells := rowCells(term, row)
			for col := 0; col < len(cells); col++ {
				if !cells[col].IsBlank() && cellRune(cells[col]) != ' ' {
					if !found {
						first, found = Point{Row: row, Col: col}, true
					}
					last = Point{Row: row, Col: col}
				}
			}
		}
		if found {
			start, end = first, last
		} else {
			end = start
		}
	}
	s.anchor, s.cursor = start, end
	s.bind(term)
	return s
}

// Text returns the selected text with trailing whitespace trimmed.
func (s *Selection) Text(term govt.HistoryReader) string {
	return s.TextTrim(term, true)
}

// TextTrim returns the selected text. Soft-wrapped rows are joined without a
// newline. When trim is set, trailing whitespace on each row is removed.
func (s *Selection) TextTrim(term govt.HistoryReader, trim bool) string {
	if term == nil || s == nil {
		return ""
	}
	term, release := scopedHistory(term)
	defer release()
	r, ok := s.Resolve(term)
	if !ok || r.Start.Row < 0 || r.Start.Row >= term.HistoryLen() {
		return ""
	}
	if s.rectangle {
		return s.rectangleText(term, trim, r)
	}
	startCol, endRow, endCol, ok := selectionTextBounds(term, r)
	if !ok {
		return ""
	}
	rows := endRow - r.Start.Row + 1
	est := rows * (max(endCol-startCol, 0) + 2)
	out := make([]byte, 0, est)
	scratch := make([]byte, 0, max(endCol-startCol, 0)+16)
	haveLine := false
	prevWrap := false
	lastNonEmptyEnd := 0
	for row := r.Start.Row; row <= endRow; row++ {
		cells := rowCells(term, row)
		start, end := 0, len(cells)-1
		if row == r.Start.Row {
			start = startCol
		}
		if row == endRow {
			end = endCol
		}
		scratch = rowLineScratch(scratch, cells, start, end, trim)
		if haveLine && !prevWrap {
			out = append(out, '\n')
		}
		out = append(out, scratch...)
		haveLine = true
		prevWrap = rowWrapped(term, row)
		if trim && len(scratch) > 0 {
			lastNonEmptyEnd = len(out)
		}
	}
	if trim && lastNonEmptyEnd < len(out) {
		out = out[:lastNonEmptyEnd]
	}
	return string(out)
}

func selectionTextBounds(term govt.HistoryReader, r Range) (startCol, endRow, endCol int, ok bool) {
	lastWritten := lastWrittenRow(term)
	if lastWritten < 0 || r.Start.Row > lastWritten {
		return 0, 0, 0, false
	}
	endRow, endCol = r.End.Row, r.End.Col
	if endRow+1 < term.HistoryLen() {
		cells := rowCells(term, endRow)
		if endCol >= 0 && endCol == len(cells)-1 && cells[endCol].Cont {
			next := rowCells(term, endRow+1)
			if len(next) > 1 && next[0].Wide {
				endRow++
				endCol = 1
			}
		}
	}
	if endRow > lastWritten {
		endRow = lastWritten
		endCol = rowLen(term, endRow) - 1
	}
	startCol = r.Start.Col
	if startCol < 0 {
		startCol = 0
	}
	if startCol > 0 && startCol < rowLen(term, r.Start.Row) {
		if cells := rowCells(term, r.Start.Row); cells[startCol].Cont {
			startCol--
		}
	}
	return startCol, endRow, endCol, true
}

func rowLineScratch(scratch []byte, cells []govt.Cell, start, end int, trim bool) []byte {
	if end >= len(cells) {
		end = len(cells) - 1
	}
	for end >= start && cells[end].Rune == 0 && !cells[end].Cont && !cells[end].Wide && cells[end].CombiningLen() == 0 {
		end--
	}
	scratch = scratch[:0]
	for col := start; col <= end; col++ {
		c := cells[col]
		if c.Cont {
			continue
		}
		if c.Rune == 0 {
			scratch = append(scratch, ' ')
			continue
		}
		scratch = utf8.AppendRune(scratch, c.Rune)
		for _, cw := range c.CombiningRunes() {
			scratch = utf8.AppendRune(scratch, cw)
		}
	}
	if trim {
		return trimSpacesRight(scratch)
	}
	for _, c := range cells {
		if c.Rune != 0 || c.Wide || c.CombiningLen() > 0 {
			return scratch
		}
	}
	return scratch[:0]
}

// lastWrittenRow returns the last history row with a non-space cell, or -1.
func lastWrittenRow(term govt.HistoryReader) int {
	for row := term.HistoryLen() - 1; row >= 0; row-- {
		for _, c := range rowCells(term, row) {
			if !c.IsBlank() && cellRune(c) != ' ' {
				return row
			}
		}
	}
	return -1
}

func (s *Selection) rectangleText(term govt.HistoryReader, trim bool, r Range) string {
	rows := r.End.Row - r.Start.Row + 1
	cols := max(r.End.Col-r.Start.Col, 0) + 1
	out := make([]byte, 0, rows*(cols+1))
	scratch := make([]byte, 0, cols+8)
	for row := r.Start.Row; row <= r.End.Row; row++ {
		if row > r.Start.Row {
			out = append(out, '\n')
		}
		if row < 0 || row >= term.HistoryLen() {
			continue
		}
		cells := rowCells(term, row)
		start, end := r.Start.Col, r.End.Col
		if start < 0 {
			start = 0
		}
		if end >= len(cells) {
			end = len(cells) - 1
		}
		for end >= start && cells[end].Rune == 0 && !cells[end].Cont && !cells[end].Wide && cells[end].CombiningLen() == 0 {
			end--
		}
		scratch = scratch[:0]
		for col := start; col <= end; col++ {
			c := cells[col]
			if c.Cont {
				continue
			}
			if c.Rune == 0 {
				scratch = append(scratch, ' ')
				continue
			}
			scratch = utf8.AppendRune(scratch, c.Rune)
			for _, cw := range c.CombiningRunes() {
				scratch = utf8.AppendRune(scratch, cw)
			}
		}
		if trim {
			scratch = trimSpacesRight(scratch)
		}
		out = append(out, scratch...)
	}
	return string(out)
}

func trimSpacesRight(b []byte) []byte {
	for len(b) > 0 && b[len(b)-1] == ' ' {
		b = b[:len(b)-1]
	}
	return b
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
