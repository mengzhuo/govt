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

		Rows:  make([]Row, rows),
		Dirty: make([]bool, rows),
	}
	for y := 0; y < rows; y++ {
		rv := t.HistoryRow(top + y)
		f.Rows[y] = Row{ID: rv.ID, Gen: rv.Gen, Wrapped: rv.Wrapped, Cells: rv.Cells}
		f.Dirty[y] = true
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
	f := Capture(t)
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
		if x.Rune != y.Rune || x.Style != y.Style || x.Link != y.Link || x.Wide != y.Wide || x.Cont != y.Cont {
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
