package govt

import "sync"

// ReadView is a consistent read-only view of a Terminal obtained from
// AcquireReadView or passed to WithReadView. It is only valid while that view
// is held; do not retain it or its borrowed row slices after Release.
type ReadView struct {
	t *Terminal
}

var readViewPool = sync.Pool{New: func() any { return new(ReadView) }}

// AcquireReadView takes the terminal read lock and returns a view that stays
// consistent until Release. While it is held, multiple readers may proceed
// and writers wait. The caller must call Release exactly once. The returned
// view and its borrowed row slices must not outlive the lease. Code holding a
// lease must not call Terminal or Screen methods (they would re-lock).
func (t *Terminal) AcquireReadView() *ReadView {
	if t == nil {
		return &ReadView{}
	}
	t.mu.RLock()
	v := readViewPool.Get().(*ReadView)
	v.t = t
	return v
}

// Release ends a read view acquired with AcquireReadView. Calling Release on a
// nil or already released view is a no-op.
func (v *ReadView) Release() {
	if v == nil || v.t == nil {
		return
	}
	t := v.t
	v.t = nil
	t.mu.RUnlock()
	readViewPool.Put(v)
}

// WithReadView holds the terminal read lock while fn reads a consistent view.
// It is the scoped form of AcquireReadView; fn must not call Terminal or Screen
// methods or retain the view. Hot paths can call AcquireReadView/Release to
// avoid a callback closure.
func (t *Terminal) WithReadView(fn func(ReadView)) {
	if t == nil || fn == nil {
		return
	}
	v := t.AcquireReadView()
	defer v.Release()
	fn(*v)
}

// HistoryLen returns the number of history rows visible at the current width.
func (v ReadView) HistoryLen() int { return v.t.screen.lockedHistoryLen() }

// HistoryRow returns a copy of one history row.
func (v ReadView) HistoryRow(row int) RowView { return v.t.screen.lockedHistoryRow(row) }

// HistoryRowRef returns one history row as a borrowed view valid only while
// the read-view lease is held. Scrollback rows are decoded into the bounded
// decode cache; visible-screen cells alias the live grid.
func (v ReadView) HistoryRowRef(row int) RowView { return v.t.screen.lockedHistoryRowRef(row) }

// HistoryRowInto returns one history row, decoding a scrollback row into dst
// (growing and returning a replacement when its capacity is too small). The
// returned cells are valid only for the current read-view lease and until the
// next call that reuses the same scratch: for a cold row they usually alias
// dst; for a visible row they alias the live grid. Reuse the returned scratch
// slice for the next call to avoid an allocation per row.
func (v ReadView) HistoryRowInto(row int, dst []Cell) (RowView, []Cell) {
	s := v.t.screen
	if row < 0 || row >= s.lockedHistoryLen() {
		return RowView{}, dst
	}
	if row < s.scrollback.Len() {
		r := decodeHistoryRowInto(&s.scrollback.log, row, dst)
		return RowView{
			Cells: r.Cells, ID: r.ID, Gen: r.Gen, Wrapped: r.Wrapped,
			Styled: r.Styled, Prompt: r.Prompt,
		}, r.Cells
	}
	r := s.lines[row-s.scrollback.Len()]
	return RowView{
		Cells: r.Cells, ID: r.ID, Gen: r.Gen, Wrapped: r.Wrapped,
		Styled: r.Styled, Prompt: r.Prompt,
	}, dst
}

// RowID returns the logical line ID of a history row.
func (v ReadView) RowID(row int) uint64 { return v.t.screen.lockedHistoryRowID(row) }

// HistoryRowLen returns the column count of a history row without decoding it.
func (v ReadView) HistoryRowLen(row int) int { return v.t.lockedHistoryRowLen(row) }

// HistoryRowWrapped reports soft-wrap metadata without decoding the row.
func (v ReadView) HistoryRowWrapped(row int) bool { return v.t.lockedHistoryRowWrapped(row) }

// Size returns the terminal size in cells.
func (v ReadView) Size() (cols, rows int) { return v.t.cols, v.t.rows }

// Revision returns the terminal revision counter.
func (v ReadView) Revision() uint64 { return v.t.revision }

// Viewport returns the current scroll position.
func (v ReadView) Viewport() Viewport { return v.t.lockedViewport() }

// Cursor returns the active cursor.
func (v ReadView) Cursor() Cursor { return v.t.screen.cursor }

// Title returns the window title.
func (v ReadView) Title() string { return v.t.title }

// PaletteSnapshot returns a copy of the active palette.
func (v ReadView) PaletteSnapshot() Palette { return v.t.lockedPaletteSnapshot() }

// PaletteRef returns the immutable active palette. Do not modify it.
func (v ReadView) PaletteRef() *Palette { return v.t.palette }

// DefaultForeground returns the default foreground color.
func (v ReadView) DefaultForeground() Color { return v.t.defaultFG }

// DefaultBackground returns the default background color.
func (v ReadView) DefaultBackground() Color { return v.t.defaultBG }

// CursorColor returns the default cursor color.
func (v ReadView) CursorColor() Color { return v.t.cursorColor }

// Hyperlinks returns the immutable hyperlink table.
func (v ReadView) Hyperlinks() map[uint32]string { return v.t.lockedHyperlinks() }

// HyperlinkURI returns the URI for one link id while the read lease is held.
func (v ReadView) HyperlinkURI(id uint32) string { return v.t.lockedHyperlinkURI(id) }

// CachedHyperlinks returns the current immutable id-to-URI snapshot if one is
// already built, without triggering a build. It returns nil when no snapshot
// is cached. Call Hyperlinks to build the full snapshot on demand.
func (v ReadView) CachedHyperlinks() map[uint32]string {
	v.t.linkSnapMu.Lock()
	defer v.t.linkSnapMu.Unlock()
	return v.t.hyperlinks
}

// HyperlinkCount returns the number of live hyperlink slots.
func (v ReadView) HyperlinkCount() int { return v.t.linkCount }
