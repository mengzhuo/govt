// Package render builds immutable snapshots of terminal state for a renderer.
// It does not draw, load fonts, or apply themes.
package render

import (
	"strings"
	"unicode/utf8"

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

// AppendText appends the row text, with trailing blanks removed, to dst and
// returns the extended slice. Callers that assemble a whole screen's text
// can pass one buffer and avoid a separate string allocation per row.
func (r Row) AppendText(dst []byte) []byte {
	last := len(r.Cells) - 1
	for last >= 0 {
		c := r.Cells[last]
		if c.Cont || c.IsBlank() {
			last--
			continue
		}
		break
	}
	for i := 0; i <= last; i++ {
		c := r.Cells[i]
		if c.Cont {
			continue
		}
		if c.Rune == 0 {
			dst = append(dst, ' ')
			continue
		}
		dst = utf8.AppendRune(dst, c.Rune)
		for _, cr := range c.CombiningRunes() {
			dst = utf8.AppendRune(dst, cr)
		}
	}
	return dst
}

// AppendText appends the text of every row, separated by newlines, to dst.
// It builds the whole frame's text with a single caller-owned buffer.
func (f Frame) AppendText(dst []byte) []byte {
	for i, r := range f.Rows {
		if i > 0 {
			dst = append(dst, '\n')
		}
		dst = r.AppendText(dst)
	}
	return dst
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
	// Hyperlinks maps the link ids referenced by Rows to their URIs. For a
	// Terminal/ReadView source it is either the cached full snapshot or, when
	// that is cold, a visible-only map built at capture.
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

type rowIntoSource interface {
	HistoryRowInto(row int, dst []govt.Cell) (govt.RowView, []govt.Cell)
}

type readViewSource interface {
	AcquireReadView() *govt.ReadView
}

type hyperlinkResolver interface {
	HyperlinkURI(id uint32) string
}

type hyperlinkCacheSource interface {
	CachedHyperlinks() map[uint32]string
	HyperlinkCount() int
}

func capture(t govt.SnapshotSource, allDirty bool) Frame {
	return captureInto(nil, t, allDirty)
}

func captureInto(b *FrameBuffer, t govt.SnapshotSource, allDirty bool) Frame {
	if vs, ok := t.(readViewSource); ok {
		v := vs.AcquireReadView()
		defer v.Release()
		return captureReadView(b, v, allDirty)
	}
	return captureReadView(b, t, allDirty)
}

// captureReadView is the body of captureInto; Terminal passes a ReadView so
// the whole capture takes the terminal read lock once.
func captureReadView(b *FrameBuffer, t govt.SnapshotSource, allDirty bool) Frame {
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
	into, hasInto := t.(rowIntoSource)
	borrowed := hasRefs || hasInto
	var flat []govt.Cell
	if borrowed && cols > 0 && rows > 0 {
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
		var dst []govt.Cell
		if flat != nil {
			dst = flat[y*cols : (y+1)*cols]
		}
		var rv govt.RowView
		switch {
		case hasInto:
			// Decode cold scrollback directly into the frame's cell storage.
			rv, _ = into.HistoryRowInto(top+y, dst)
		case hasRefs:
			rv = refs.HistoryRowRef(top + y)
		default:
			rv = t.HistoryRow(top + y)
		}
		cells := rv.Cells
		if borrowed && len(cells) == cols {
			if len(cells) > 0 && &cells[0] != &dst[0] {
				copy(dst, cells)
			}
			cells = dst
		} else if borrowed {
			dst := make([]govt.Cell, len(cells))
			copy(dst, cells)
			cells = dst
		}
		f.Rows[y] = Row{ID: rv.ID, Gen: rv.Gen, Wrapped: rv.Wrapped, Cells: cells}
	}
	f.Hyperlinks = captureHyperlinks(t, f.Rows)
	if b != nil {
		if cap(b.dirty) < rows {
			b.dirty = make([]bool, rows)
		} else {
			b.dirty = b.dirty[:rows]
			clear(b.dirty)
		}
		f.Dirty = b.dirty
	} else if allDirty {
		f.Dirty = make([]bool, rows)
	}
	if allDirty {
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
	return diff(prev, next, nil)
}

// diff is Diff with optional caller-provided dirty scratch. scratch is
// reused when it is large enough; a new slice is allocated otherwise.
func diff(prev *Frame, next Frame, scratch []bool) Frame {
	if cap(scratch) < len(next.Rows) {
		scratch = make([]bool, len(next.Rows))
	} else {
		scratch = scratch[:len(next.Rows)]
		clear(scratch)
	}
	next.Dirty = scratch
	if prev == nil {
		for i := range next.Dirty {
			next.Dirty[i] = true
		}
		return next
	}
	if prev.Revision != 0 && prev.Revision == next.Revision &&
		prev.Cols == next.Cols && prev.Height == next.Height && len(prev.Rows) == len(next.Rows) {
		return next
	}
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

// DiffInto is Diff with caller-provided dirty scratch. When cap(dirty) is at
// least len(next.Rows) the slice is reused and no new dirty allocation
// happens; otherwise DiffInto allocates. The returned Frame owns the slice
// (aliased or fresh); the caller must not write to it again while the frame
// is live.
func DiffInto(prev *Frame, next Frame, dirty []bool) Frame {
	return diff(prev, next, dirty)
}

// Tracker captures frames and marks rows changed since the previous capture.
// Each Capture allocates fresh storage, so callers may retain frames across
// later captures. Use BufferedTracker to avoid those per-frame allocations.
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

// BufferedTracker is a Tracker that reuses two alternating FrameBuffers.
// After the first two captures at a given size, Capture allocates no new
// row, cell or dirty storage. The tradeoff is frame lifetime: the frame
// BufferedTracker is a Tracker that reuses two alternating FrameBuffers and
// stores the previous frame by value, so after the first two captures at a
// given size, Capture allocates nothing.
// The tradeoff is frame lifetime: the frame
// returned by capture N is invalidated by capture N+2, so use each frame
// (and optionally the previous one) before capturing two more frames. The
// tracker itself is not safe for concurrent use.
type BufferedTracker struct {
	bufs     [2]FrameBuffer
	prev     Frame
	havePrev bool

	next int
}

// Capture snapshots t, computes dirty rows relative to the previous capture
// and returns a frame that stays valid until the second subsequent Capture.
func (tr *BufferedTracker) Capture(t govt.SnapshotSource) Frame {
	if t == nil {
		tr.havePrev = false
		return Frame{}
	}
	b := &tr.bufs[tr.next%2]
	tr.next++
	f := captureInto(b, t, false)
	if !tr.havePrev {
		f = diff(nil, f, b.dirty)
	} else {
		f = diff(&tr.prev, f, b.dirty)
	}
	tr.prev = f
	tr.havePrev = true
	return f
}

type paletteSource interface {
	PaletteRef() *govt.Palette
}

// frameHyperlinks builds a snapshot only for link ids referenced by the
// captured rows. The terminal's full live link table can include links that
// are only present in scrollback or have not been drawn; copying it on every
// capture made link-heavy output quadratic.
func captureHyperlinks(t govt.SnapshotSource, rows []Row) map[uint32]string {
	hr, ok := t.(hyperlinkResolver)
	if !ok {
		return t.Hyperlinks()
	}
	if cs, ok := t.(hyperlinkCacheSource); ok {
		if cached := cs.CachedHyperlinks(); cached != nil {
			return cached
		}
		links := frameHyperlinks(hr, rows)
		if len(links) == cs.HyperlinkCount() {
			// Every live link is visible: let the shared full snapshot warm
			// the cache so unchanged frames return it without rebuilding.
			return t.Hyperlinks()
		}
		return links
	}
	return frameHyperlinks(hr, rows)
}

func frameHyperlinks(hr hyperlinkResolver, rows []Row) map[uint32]string {
	var links map[uint32]string
	for i := range rows {
		for _, c := range rows[i].Cells {
			id := c.Link
			if id == 0 {
				continue
			}
			if _, ok := links[id]; ok {
				continue
			}
			if links == nil {
				links = make(map[uint32]string)
			}
			if uri := hr.HyperlinkURI(id); uri != "" {
				links[id] = uri
			}
		}
	}
	return links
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
