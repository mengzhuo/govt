package selection

import "github.com/mengzhuo/govt"

type rowMeta interface {
	HistoryRowLen(int) int
	HistoryRowWrapped(int) bool
}

type rowRefReader interface {
	HistoryRowRef(int) govt.RowView
}

func rowLen(term govt.HistoryReader, row int) int {
	if m, ok := term.(rowMeta); ok {
		return m.HistoryRowLen(row)
	}
	return len(rowCells(term, row))
}

func rowWrapped(term govt.HistoryReader, row int) bool {
	if m, ok := term.(rowMeta); ok {
		return m.HistoryRowWrapped(row)
	}
	return term.HistoryRow(row).Wrapped
}

// rowCells returns the cells of a history row for immediate read-only use.
// When the reader supports HistoryRowRef the slice aliases its storage and
// must not be retained or modified.
func rowCells(term govt.HistoryReader, row int) []govt.Cell {
	if r, ok := term.(rowRefReader); ok {
		return r.HistoryRowRef(row).Cells
	}
	return term.HistoryRow(row).Cells
}

// scratchHistory reuses one cell buffer for sequential history row reads made
// through a ReadView lease. A returned row view is only valid until the next
// rowCells call, which is how selection's row helpers already consume rows.
type scratchHistory struct {
	view    *govt.ReadView
	scratch []govt.Cell
}

func (r *scratchHistory) HistoryLen() int      { return r.view.HistoryLen() }
func (r *scratchHistory) Revision() uint64     { return r.view.Revision() }
func (r *scratchHistory) RowID(row int) uint64 { return r.view.RowID(row) }
func (r *scratchHistory) Size() (col, row int) { return r.view.Size() }
func (r *scratchHistory) HistoryRow(row int) govt.RowView {
	rv, scratch := r.view.HistoryRowInto(row, r.scratch)
	r.scratch = scratch
	return rv
}
func (r *scratchHistory) HistoryRowRef(row int) govt.RowView { return r.HistoryRow(row) }
func (r *scratchHistory) HistoryRowLen(row int) int          { return r.view.HistoryRowLen(row) }
func (r *scratchHistory) HistoryRowWrapped(row int) bool     { return r.view.HistoryRowWrapped(row) }

// scopedHistory takes a read lease when term supports one and wraps row reads
// with a reusable scratch buffer. Callers must invoke release.
func scopedHistory(term govt.HistoryReader) (govt.HistoryReader, func()) {
	switch t := term.(type) {
	case interface{ AcquireReadView() *govt.ReadView }:
		v := t.AcquireReadView()
		return &scratchHistory{view: v}, v.Release
	case *govt.ReadView:
		return &scratchHistory{view: t}, func() {}
	case govt.ReadView:
		v := t
		return &scratchHistory{view: &v}, func() {}
	default:
		return term, func() {}
	}
}

// scopedScreen is scopedHistory for entry points that also need Size.
func scopedScreen(term Screen) (Screen, func()) {
	wrapped, release := scopedHistory(term)
	if s, ok := wrapped.(Screen); ok {
		return s, release
	}
	return term, release
}
