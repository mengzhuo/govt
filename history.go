package govt

import "sync/atomic"

var rowIDCounter atomic.Uint64
var rowGenCounter atomic.Uint64

func newRowID() uint64  { return rowIDCounter.Add(1) }
func newRowGen() uint64 { return rowGenCounter.Add(1) }

// RowView is an immutable copy of one history row.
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
func (t *Terminal) HistoryLen() int { return t.screen.HistoryLen() }

// HistoryCell returns a cell in history coordinates. Row 0 is the oldest
// scrollback row; HistoryLen()-1 is the bottom visible row.
func (t *Terminal) HistoryCell(row, col int) Cell { return t.screen.HistoryCell(row, col) }

// HistoryRow returns an immutable copy of a history row.
func (t *Terminal) HistoryRow(row int) RowView { return t.screen.HistoryRow(row) }

// HistoryRowRef returns a history row view whose Cells slice aliases terminal
// storage. The view is only valid until the next terminal mutation; callers
// that retain it must copy the cells or use HistoryRow.
func (t *Terminal) HistoryRowRef(row int) RowView { return t.screen.HistoryRowRef(row) }

// HistoryRowLen returns the cell count of a history row without copying it.
func (t *Terminal) HistoryRowLen(row int) int {
	r, ok := t.screen.historyRow(row)
	if !ok {
		return 0
	}
	return len(r.Cells)
}

// HistoryRowWrapped reports whether a history row soft-wraps without copying it.
func (t *Terminal) HistoryRowWrapped(row int) bool {
	r, ok := t.screen.historyRow(row)
	if !ok {
		return false
	}
	return r.Wrapped
}

// RowID returns the logical-line ID for a history row. Wrapped rows share an
// ID, and the ID survives scrolling and reflow.
func (t *Terminal) RowID(row int) uint64 { return t.screen.HistoryRowID(row) }

// HistoryCell returns a cell in history coordinates.
func (s *Screen) HistoryCell(row, col int) Cell {
	r, ok := s.historyRow(row)
	if !ok || col < 0 || col >= len(r.Cells) {
		return Cell{}
	}
	c := r.Cells[col]
	c.Combining = c.Combining.Clone()
	return c
}

// HistoryRow returns an immutable copy of a history row.
func (s *Screen) HistoryRow(row int) RowView {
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

// HistoryRowRef returns a history row view whose Cells slice aliases screen
// storage. It is only valid until the next screen mutation.
func (s *Screen) HistoryRowRef(row int) RowView {
	r, ok := s.historyRow(row)
	if !ok {
		return RowView{}
	}
	return RowView{Cells: r.Cells, Wrapped: r.Wrapped, ID: r.ID, Gen: r.Gen, Styled: r.Styled, Prompt: r.Prompt}
}

// RowID returns the logical-line ID for a history row.
func (s *Screen) RowID(row int) uint64 { return s.HistoryRowID(row) }

// HistoryRowID returns the logical-line ID for a history row.
func (s *Screen) HistoryRowID(row int) uint64 {
	r, ok := s.historyRow(row)
	if !ok {
		return 0
	}
	return r.ID
}

func (s *Screen) historyRow(row int) (Row, bool) {
	if row < 0 || row >= s.HistoryLen() {
		return Row{}, false
	}
	if row < s.scrollback.Len() {
		return s.scrollback.At(row), true
	}
	return s.lines[row-s.scrollback.Len()], true
}

// DefaultCursorStyle returns the style used by reset.
func (t *Terminal) DefaultCursorStyle() (CursorStyle, bool) {
	return t.primary.defaultCursorStyle, t.primary.defaultCursorBlink
}

// SetDefaultCursor configures the cursor shape used by a full reset and
// applies it to the active cursor immediately.
func (t *Terminal) SetDefaultCursor(style CursorStyle, blink bool) {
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
func (t *Terminal) Viewport() Viewport { return Viewport{Offset: t.viewportOffset, Rows: t.rows} }

// ScrollBy scrolls the viewport by rows. Positive values move toward older
// history; negative values move toward the bottom.
func (t *Terminal) ScrollBy(rows int) {
	t.viewportOffset += rows
	t.clampViewport()
}

// ScrollToRow scrolls so history row is the top visible row, when possible.
func (t *Terminal) ScrollToRow(row int) {
	top := t.screen.HistoryLen() - t.rows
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
func (t *Terminal) ScrollToBottom() { t.viewportOffset = 0 }

// AtBottom reports whether the viewport is at the live bottom.
func (t *Terminal) AtBottom() bool { return t.viewportOffset == 0 }

func (t *Terminal) clampViewport() {
	max := t.screen.HistoryLen() - t.rows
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
func (t *Terminal) TopHistoryRow() int {
	top := t.screen.HistoryLen() - t.rows - t.viewportOffset
	if top < 0 {
		return 0
	}
	return top
}
