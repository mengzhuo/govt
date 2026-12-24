package govt

import "sync/atomic"

var rowIDCounter atomic.Uint64
var rowGenCounter atomic.Uint64

func newRowID() uint64  { return rowIDCounter.Add(1) }
func newRowGen() uint64 { return rowGenCounter.Add(1) }

// RowView is one history row. HistoryRow returns a caller-owned copy.
// HistoryRowRef, WithHistoryRow, ReadView.HistoryRowRef and
// ReadView.HistoryRowInto return borrowed views: scrollback cells are decoded
// on demand (from the decode cache or a scratch buffer), while visible-screen
// cells alias the live grid. Borrowed Cells must not be modified and are valid
// only for the lifetime documented by the call that returned them.
type RowView struct {
	Cells   []Cell
	ID      uint64
	Gen     uint64
	Wrapped bool
	Styled  bool
	Prompt  SemanticPromptKind
}

// Text returns the row text with trailing blanks removed.
func (r RowView) Text() string { return rowText(Row{Cells: r.Cells, Wrapped: r.Wrapped}) }

// Cell returns column x, or an empty cell when out of range.
func (r RowView) Cell(x int) Cell {
	if x < 0 || x >= len(r.Cells) {
		return Cell{}
	}
	return r.Cells[x]
}

// HistoryLen returns the number of rows available to a scrollback renderer.
func (t *Terminal) lockedHistoryLen() int { return t.screen.lockedHistoryLen() }

// HistoryCell returns a cell in history coordinates. Row 0 is the oldest
// scrollback row; HistoryLen()-1 is the bottom visible row.
func (t *Terminal) lockedHistoryCell(row, col int) Cell { return t.screen.lockedHistoryCell(row, col) }

// HistoryRow returns an immutable copy of a history row.
func (t *Terminal) lockedHistoryRow(row int) RowView { return t.screen.lockedHistoryRow(row) }

// HistoryRowRef returns a borrowed history row view. Scrollback rows are
// decoded into the bounded decode cache on demand; visible-screen rows alias
// the live grid. The view is valid only until the next terminal mutation (and
// must not be read concurrently with writers); callers that retain it must
// copy the cells or use HistoryRow. WithHistoryRow and HistoryRowText confine
// the borrow automatically and are preferred.
func (t *Terminal) lockedHistoryRowRef(row int) RowView { return t.screen.lockedHistoryRowRef(row) }

// WithHistoryRow calls fn with a borrowed read-only view of one history row.
// The view may point at decoded scrollback cache cells or the live grid: code
// inside fn must not modify the cells, mutate the terminal, or retain the view
// after fn returns. fn runs while the terminal's read lock is held and must
// not call Terminal or Screen methods (that would deadlock). If the data must
// outlive the borrow, copy it or use HistoryRow.
func (t *Terminal) lockedWithHistoryRow(row int, fn func(RowView)) {
	t.screen.lockedWithHistoryRow(row, fn)
}

// HistoryRowText returns the text of a history row with trailing blanks
// removed, without materialising its cells.
func (t *Terminal) lockedHistoryRowText(row int) string { return t.screen.lockedHistoryRowText(row) }

// HistoryRowLen returns the cell count of a history row without copying it.
func (t *Terminal) lockedHistoryRowLen(row int) int {
	s := t.screen
	if row < 0 || row >= s.lockedHistoryLen() {
		return 0
	}
	if row < s.scrollback.Len() {
		return s.scrollback.metaAt(row).Columns
	}
	return len(s.lines[row-s.scrollback.Len()].Cells)
}

// HistoryRowWrapped reports whether a history row soft-wraps without copying it.
func (t *Terminal) lockedHistoryRowWrapped(row int) bool {
	s := t.screen
	if row < 0 || row >= s.lockedHistoryLen() {
		return false
	}
	if row < s.scrollback.Len() {
		return s.scrollback.metaAt(row).Wrapped
	}
	return s.lines[row-s.scrollback.Len()].Wrapped
}

// RowID returns the logical-line ID for a history row. Wrapped rows share an
// ID, and the ID survives scrolling and reflow.
func (t *Terminal) lockedRowID(row int) uint64 { return t.screen.lockedHistoryRowID(row) }

// HistoryCell returns a cell in history coordinates.
func (s *Screen) lockedHistoryCell(row, col int) Cell {
	if row < 0 || row >= s.lockedHistoryLen() || col < 0 || col >= s.cols {
		return Cell{}
	}
	if row < s.scrollback.Len() {
		c := historyCellFromLog(&s.scrollback.log, row, col)
		c.Combining = c.Combining.Clone()
		return c
	}
	r := s.lines[row-s.scrollback.Len()]
	if col >= len(r.Cells) {
		return Cell{}
	}
	c := r.Cells[col]
	c.Combining = c.Combining.Clone()
	return c
}

// HistoryRow returns an immutable copy of a history row.
func (s *Screen) lockedHistoryRow(row int) RowView {
	r, ok := s.historyRow(row)
	if !ok {
		return RowView{}
	}
	cells := make([]Cell, len(r.Cells))
	copy(cells, r.Cells)
	for i := range cells {
		cells[i].Combining = cells[i].Combining.Clone()
	}
	return RowView{Cells: cells, Wrapped: r.Wrapped, ID: r.ID, Gen: r.Gen, Styled: r.Styled, Prompt: r.Prompt}
}

// HistoryRowRef returns a borrowed history row view. Scrollback rows are
// decoded into the bounded decode cache on demand; visible-screen rows alias
// the live grid. It is valid only until the next screen mutation and is not
// guarded after the call returns; do not use it concurrently with writers.
// Use WithHistoryRow for synchronized access or HistoryRow for a retained copy.
func (s *Screen) lockedHistoryRowRef(row int) RowView {
	r, ok := s.historyRow(row)
	if !ok {
		return RowView{}
	}
	return RowView{Cells: r.Cells, Wrapped: r.Wrapped, ID: r.ID, Gen: r.Gen, Styled: r.Styled, Prompt: r.Prompt}
}

// WithHistoryRow calls fn with a borrowed read-only view of one history row.
// Cells may be decoded scrollback cache cells or live grid cells; the same
// lifetime rules as HistoryRowRef apply. fn runs while the read lock is held
// and must not call Terminal or Screen methods (that would deadlock).
func (s *Screen) lockedWithHistoryRow(row int, fn func(RowView)) {
	if fn == nil {
		return
	}
	rv, ok := s.historyRow(row)
	if !ok {
		fn(RowView{})
		return
	}
	fn(RowView{Cells: rv.Cells, Wrapped: rv.Wrapped, ID: rv.ID, Gen: rv.Gen, Styled: rv.Styled, Prompt: rv.Prompt})
}

// HistoryRowText returns the text of a history row without materialising cells.
func (s *Screen) lockedHistoryRowText(row int) string {
	if row < 0 || row >= s.lockedHistoryLen() {
		return ""
	}
	if row < s.scrollback.Len() {
		return historyRowText(&s.scrollback.log, row)
	}
	return rowText(s.lines[row-s.scrollback.Len()])
}

// RowID returns the logical-line ID for a history row.
func (s *Screen) lockedRowID(row int) uint64 { return s.lockedHistoryRowID(row) }

// HistoryRowID returns the logical-line ID for a history row.
func (s *Screen) lockedHistoryRowID(row int) uint64 {
	if row < 0 || row >= s.lockedHistoryLen() {
		return 0
	}
	if row < s.scrollback.Len() {
		return s.scrollback.metaAt(row).ID
	}
	return s.lines[row-s.scrollback.Len()].ID
}

// appendHistoryText appends all history rows in order, separated by newlines,
// without a trailing newline. Scrollback rows are decoded from their log text
// and spans; the visible rows come from the live grid.
func (s *Screen) appendHistoryText(dst []byte) []byte {
	n := s.lockedHistoryLen()
	sb := s.scrollback.Len()
	for i := 0; i < n; i++ {
		if i > 0 {
			dst = append(dst, '\n')
		}
		if i < sb {
			dst = appendHistoryRowText(dst, &s.scrollback.log, i)
		} else {
			dst = appendRowText(dst, s.lines[i-sb])
		}
	}
	return dst
}

// lockedAppendHistoryText is the Terminal wrapper for appendHistoryText.
func (t *Terminal) lockedAppendHistoryText(dst []byte) []byte { return t.screen.appendHistoryText(dst) }

func (s *Screen) historyRow(row int) (Row, bool) {
	if row < 0 || row >= s.lockedHistoryLen() {
		return Row{}, false
	}
	if row < s.scrollback.Len() {
		return s.scrollback.At(row), true
	}
	return s.lines[row-s.scrollback.Len()], true
}

// DefaultCursorStyle returns the style used by reset.
func (t *Terminal) lockedDefaultCursorStyle() (CursorStyle, bool) {
	return t.primary.defaultCursorStyle, t.primary.defaultCursorBlink
}

// SetDefaultCursor configures the cursor shape used by a full reset and
// applies it to the active cursor immediately.
func (t *Terminal) lockedSetDefaultCursor(style CursorStyle, blink bool) {
	for _, s := range []*Screen{t.primary, t.alt} {
		s.defaultCursorStyle = style
		s.defaultCursorBlink = blink
	}
	if t.screen.cursorDefault {
		t.screen.cursor.Style = style
		t.screen.cursor.Blink = blink
	}
	t.touch()
}

// Viewport is a read-only view of the scroll position. Offset is the number
// of rows scrolled above the bottom; zero means the live bottom.
type Viewport struct {
	Offset int
	Rows   int
}

// Viewport returns the current scroll position.
func (t *Terminal) lockedViewport() Viewport { return Viewport{Offset: t.viewportOffset, Rows: t.rows} }

// ScrollBy scrolls the viewport by rows. Positive values move toward older
// history; negative values move toward the bottom.
func (t *Terminal) lockedScrollBy(rows int) {
	t.viewportOffset += rows
	t.clampViewport()
}

// ScrollToRow scrolls so history row is the top visible row, when possible.
func (t *Terminal) lockedScrollToRow(row int) {
	top := t.screen.lockedHistoryLen() - t.rows
	if top < 0 {
		top = 0
	}
	off := top - row
	if off < 0 {
		off = 0
	}
	t.viewportOffset = off
	t.clampViewport()
}

// ScrollToBottom returns the viewport to the live screen.
func (t *Terminal) lockedScrollToBottom() { t.viewportOffset = 0 }

// AtBottom reports whether the viewport is at the live bottom.
func (t *Terminal) lockedAtBottom() bool { return t.viewportOffset == 0 }

func (t *Terminal) clampViewport() {
	max := t.screen.lockedHistoryLen() - t.rows
	if max < 0 {
		max = 0
	}
	if t.viewportOffset > max {
		t.viewportOffset = max
	}
	if t.viewportOffset < 0 {
		t.viewportOffset = 0
	}
}

// TopHistoryRow returns the history index of the first visible row.
func (t *Terminal) lockedTopHistoryRow() int {
	top := t.screen.lockedHistoryLen() - t.rows - t.viewportOffset
	if top < 0 {
		return 0
	}
	return top
}
