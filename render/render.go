// Package render builds immutable snapshots of terminal state for a renderer.
// It does not draw, load fonts, or apply themes.
package render

import (
	"strings"

	"github.com/mengzhuo/govt"
)

// Row is one immutable row in a frame.
type Row struct {
	Cells   []govt.Cell
	ID      uint64
	Gen     uint64
	Wrapped bool
}

// Text returns the row text with trailing blanks removed.
func (r Row) Text() string {
	last := len(r.Cells) - 1
	for last >= 0 {
		c := r.Cells[last]
		if c.Cont || c.IsBlank() {
			last--
			continue
		}
		break
	}
	var b strings.Builder
	b.Grow(last + 1)
	for i := 0; i <= last; i++ {
		c := r.Cells[i]
		if c.Cont {
			continue
		}
		if c.Rune == 0 {
			b.WriteByte(' ')
			continue
		}
		b.WriteRune(c.Rune)
		for _, r := range c.CombiningRunes() {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Cell returns column x, or an empty cell.
func (r Row) Cell(x int) govt.Cell {
	if x < 0 || x >= len(r.Cells) {
		return govt.Cell{}
	}
	return r.Cells[x]
}

// Frame is a stable snapshot of the visible terminal viewport.
type Frame struct {
	Hyperlinks  map[uint32]string
	Title       string
	Dirty       []bool
	Rows        []Row
	Cursor      govt.Cursor
	Viewport    govt.Viewport
	Cols        int
	Height      int
	Revision    uint64
	Palette     *govt.Palette
	CursorColor govt.Color
	DefaultBG   govt.Color
	DefaultFG   govt.Color
}

// Capture returns a new frame. Every row is marked dirty because Capture has
// no previous frame to compare against; use Tracker for incremental dirty
// rows.
func Capture(t govt.SnapshotSource) Frame {
	return captureInto(nil, t, true)
}

// FrameBuffer reuses row, cell and dirty storage across captures. Frames
// returned by Capture share that storage and are invalidated by the next
// Capture call on the same buffer. A FrameBuffer is not safe for concurrent
// use, and frames from it must not be retained alongside newer frames.
type FrameBuffer struct {
	rows  []Row
	cells []govt.Cell
	dirty []bool
}

// Capture snapshots t into the buffer, marking every row dirty.
func (b *FrameBuffer) Capture(t govt.SnapshotSource) Frame {
	return captureInto(b, t, true)
}

type rowRefSource interface {
	HistoryRowRef(row int) govt.RowView
}

func capture(t govt.SnapshotSource, allDirty bool) Frame {
	return captureInto(nil, t, allDirty)
}

func captureInto(b *FrameBuffer, t govt.SnapshotSource, allDirty bool) Frame {
	if t == nil {
		return Frame{}
	}
	cols, rows := t.Size()
	vp := t.Viewport()
	top := t.HistoryLen() - rows - vp.Offset
	if top < 0 {
		top = 0
	}
	f := Frame{
		Revision: t.Revision(),
		Cols:     cols,
		Height:   rows,
		Viewport: vp,
		Cursor:   t.Cursor(),
		Title:    t.Title(),

		Palette:     paletteRef(t),
		DefaultFG:   t.DefaultForeground(),
		DefaultBG:   t.DefaultBackground(),
		CursorColor: t.CursorColor(),
		Hyperlinks:  t.Hyperlinks(),
	}
	if b != nil {
		if cap(b.rows) < rows {
			b.rows = make([]Row, rows)
		} else {
			b.rows = b.rows[:rows]
		}
		f.Rows = b.rows
	} else {
		f.Rows = make([]Row, rows)
	}
	refs, hasRefs := t.(rowRefSource)
	var flat []govt.Cell
	if hasRefs && cols > 0 && rows > 0 {
		total := cols * rows
		if b != nil {
			if cap(b.cells) < total {
				b.cells = make([]govt.Cell, total)
			} else {
				b.cells = b.cells[:total]
			}
			flat = b.cells
		} else {
			flat = make([]govt.Cell, total)
		}
	}
	for y := 0; y < rows; y++ {
		var rv govt.RowView
		if hasRefs {
			rv = refs.HistoryRowRef(top + y)
		} else {
			rv = t.HistoryRow(top + y)
		}
		cells := rv.Cells
		if hasRefs {
			if len(cells) == cols {
				dst := flat[y*cols : (y+1)*cols]
				copy(dst, cells)
				cells = dst
			} else {
				dst := make([]govt.Cell, len(cells))
				copy(dst, cells)
				cells = dst
			}
		}
		f.Rows[y] = Row{ID: rv.ID, Gen: rv.Gen, Wrapped: rv.Wrapped, Cells: cells}
	}
	if allDirty {
		if b != nil {
			if cap(b.dirty) < rows {
				b.dirty = make([]bool, rows)
			} else {
				b.dirty = b.dirty[:rows]
			}
			f.Dirty = b.dirty
		} else {
			f.Dirty = make([]bool, rows)
		}
		for i := range f.Dirty {
			f.Dirty[i] = true
		}
	}
	return f
}

// Cell returns the visible cell at (x, y).
func (f Frame) Cell(x, y int) govt.Cell {
	if y < 0 || y >= len(f.Rows) {
		return govt.Cell{}
	}
	return f.Rows[y].Cell(x)
}

// Diff returns next with Dirty rows marked by comparing it with prev. A nil
// prev marks every row dirty.
func Diff(prev *Frame, next Frame) Frame {
	if prev == nil {
		next.Dirty = make([]bool, len(next.Rows))
		for i := range next.Dirty {
			next.Dirty[i] = true
		}
		return next
	}
	if prev.Revision != 0 && prev.Revision == next.Revision &&
		prev.Cols == next.Cols && prev.Height == next.Height && len(prev.Rows) == len(next.Rows) {
		next.Dirty = make([]bool, len(next.Rows))
		return next
	}
	next.Dirty = make([]bool, len(next.Rows))
	if prev.Cols != next.Cols || prev.Height != next.Height || len(prev.Rows) != len(next.Rows) || !sameTheme(*prev, next) {
		for i := range next.Dirty {
			next.Dirty[i] = true
		}
		return next
	}
	for i := range next.Rows {
		if !sameRow(prev.Rows[i], next.Rows[i]) {
			next.Dirty[i] = true
		}
	}
	return next
}

// Tracker captures frames and marks rows changed since the previous capture.
type Tracker struct {
	prev *Frame
}

// Capture snapshots t and computes dirty rows relative to the previous call.
func (tr *Tracker) Capture(t govt.SnapshotSource) Frame {
	f := capture(t, false)
	f = Diff(tr.prev, f)
	tr.prev = &f
	return f
}

type paletteSource interface {
	PaletteRef() *govt.Palette
}

func paletteRef(t govt.SnapshotSource) *govt.Palette {
	if p, ok := t.(paletteSource); ok {
		return p.PaletteRef()
	}
	p := t.PaletteSnapshot()
	return &p
}

func sameTheme(a, b Frame) bool {
	if a.DefaultFG != b.DefaultFG || a.DefaultBG != b.DefaultBG || a.CursorColor != b.CursorColor {
		return false
	}
	if a.Palette != b.Palette {
		if a.Palette == nil || b.Palette == nil || *a.Palette != *b.Palette {
			return false
		}
	}
	if len(a.Hyperlinks) != len(b.Hyperlinks) {
		return false
	}
	for id, uri := range a.Hyperlinks {
		if b.Hyperlinks[id] != uri {
			return false
		}
	}
	return true
}

func sameRow(a, b Row) bool {
	if a.ID != b.ID || a.Wrapped != b.Wrapped || len(a.Cells) != len(b.Cells) {
		return false
	}
	if a.Gen != 0 && a.Gen == b.Gen {
		return true
	}
	for i := range a.Cells {
		x, y := a.Cells[i], b.Cells[i]
		if x.Rune != y.Rune || x.Style != y.Style || x.Link != y.Link ||
			x.Semantic != y.Semantic || x.Protected != y.Protected ||
			x.Wide != y.Wide || x.Cont != y.Cont {
			return false
		}
		xn, yn := x.CombiningLen(), y.CombiningLen()
		if xn != yn {
			return false
		}
		for j := 0; j < xn; j++ {
			if x.CombiningAt(j) != y.CombiningAt(j) {
				return false
			}
		}
	}
	return true
}
