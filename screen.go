package govt

import (
	"strings"
	"sync"
	"unicode/utf8"
	"unsafe"

	"github.com/mengzhuo/govt/internal/cellfill"
)

// Row is one line of the screen grid.
type Row struct {
	Cells []Cell
	// ID identifies the logical line this row belongs to. It survives
	// scrolling and reflow; wrapped physical rows share the same ID.
	ID uint64
	// Gen changes whenever the row content changes.
	Gen uint64
	// Wrapped is true when this row continues on the next row because the
	// text was wrapped by the terminal.
	Wrapped bool
	// Styled reports that at least one cell was written with a non-default
	// pen style.
	Styled bool
	// Blank reports that the row contains no visible cell content.
	Blank bool
	// Dirty reports that the row changed since the last clear.
	Dirty bool
	// Prompt records semantic prompt state for this row.
	Prompt SemanticPromptKind
	// HasWide records that this row currently contains a wide cell.
	HasWide bool
}

// ProtectedMode selects how DECSCA-protected cells react to erases.
type ProtectedMode uint8

const (
	ProtectedOff ProtectedMode = iota
	ProtectedISO
	ProtectedDEC
)

type SemanticPromptKind uint8

const (
	SemanticPromptNone SemanticPromptKind = iota
	SemanticPromptStartKind
	SemanticPromptContinuation
)

type printOptions struct {
	link     uint32
	autowrap bool
	insert   bool
	grapheme bool
}

// Screen is one terminal screen: a grid of cells, a cursor, scrollback and
// scrolling margins.
//
// Exported Screen methods synchronize on the same lock as their Terminal and
// are safe for concurrent use. Row(y) returns a borrowed pointer and stays
// caller-serialized like Terminal.HistoryRowRef.
type Screen struct {
	gen                   uint64
	styleAllocFail        func() bool
	spare                 [][]Cell
	lines                 []Row
	scrollback            rowRing
	saved                 savedCursor
	cursor                Cursor
	sbBytes               int
	cols, rows            int
	maxScrollback         int
	ss                    int // pending single shift: 0, 2 or 3
	pageSerial            uint64
	gl                    int
	maxScrollbackBytes    int
	top, bottom           int
	left, right           int
	pen                   Style
	lastRune              rune
	charsets              [4]Charset
	maxScrollbackBytesSet bool
	// protectedMode is ProtectedOff, ProtectedISO or ProtectedDEC.
	protectedMode ProtectedMode
	// promptClick is true when semantic prompt click-to-move is enabled.
	promptClick bool
	// semanticClick is the OSC 133 click mode.
	semanticClick      SemanticClickMode
	scrollRect         bool // DECLRMM: scrolling is limited to the left/right margins
	extendNext         bool // the cluster ends with ZWJ; join the next rune
	lastRI             bool // the previous base rune was a regional indicator
	defaultCursorStyle CursorStyle
	defaultCursorBlink bool
	cursorDefault      bool
	// reflow enables text re-wrapping when the column count changes.
	reflow bool
	mu     *sync.RWMutex
}

func newScreen(cols, rows, maxScrollback int) *Screen {
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	s := &Screen{
		gen:                newRowGen() << 32,
		cols:               cols,
		rows:               rows,
		maxScrollback:      maxScrollback,
		defaultCursorStyle: CursorBlock,
		defaultCursorBlink: true,
		mu:                 new(sync.RWMutex),
	}
	s.reset()
	return s
}

// reset restores the screen to an empty initial state.
func (s *Screen) reset() {
	s.promptClick = true
	s.semanticClick = SemanticClickNone
	s.lines = make([]Row, s.rows)
	for i := range s.lines {
		s.lines[i] = s.blankRow(Style{})
	}
	s.scrollback.Clear()
	s.sbBytes = 0
	s.spare = nil
	s.cursor = Cursor{Style: s.defaultCursorStyle, Blink: s.defaultCursorBlink, Visible: true}
	s.cursorDefault = true
	s.pen = Style{}
	s.saved = savedCursor{}
	s.top, s.bottom = 0, s.rows-1
	s.left, s.right = 0, s.cols-1
	s.charsets = [4]Charset{}
	s.gl = 0
	s.ss = 0
	s.scrollRect = false
	s.lastRune = 0
	s.extendNext = false
	s.lastRI = false
}

// Cols returns the screen width in cells.
func (s *Screen) lockedCols() int { return s.cols }

// Rows returns the screen height in cells.
func (s *Screen) lockedRows() int { return s.rows }

// Cursor returns a copy of the cursor state.
func (s *Screen) lockedCursor() Cursor { return s.cursor }

// Pen returns the currently active drawing style.
func (s *Screen) lockedPen() Style { return s.pen }

// SetStyleAllocFailure installs a test hook that simulates style allocation
// failure. It returns true when the current SGR update should be rolled back.
func (s *Screen) lockedSetStyleAllocFailure(f func() bool) { s.styleAllocFail = f }

// Margins returns the scrolling margins (inclusive, zero-based).
func (s *Screen) lockedMargins() (top, bottom, left, right int) {
	return s.top, s.bottom, s.left, s.right
}

// Cell returns the cell at (x, y). Out-of-range coordinates return an empty
// cell.
func (s *Screen) lockedCell(x, y int) Cell {
	if x < 0 || x >= s.cols || y < 0 || y >= s.rows {
		return Cell{}
	}
	return s.lines[y].Cells[x]
}

// Line returns the text of visible row y with trailing blanks removed.
func (s *Screen) lockedLine(y int) string {
	if y < 0 || y >= s.rows {
		return ""
	}
	return rowText(s.lines[y])
}

// RowWrapped reports whether visible row y is wrapped onto the next row.
func (s *Screen) lockedRowWrapped(y int) bool {
	if y < 0 || y >= s.rows {
		return false
	}
	return s.lines[y].Wrapped
}

// ScrollbackLen returns the number of rows above the visible screen.
func (s *Screen) lockedScrollbackLen() int { return s.scrollback.Len() }

// ScrollbackLine returns the text of scrollback row i, where 0 is the oldest
// retained row.
func (s *Screen) lockedScrollbackLine(i int) string {
	if i < 0 || i >= s.scrollback.Len() {
		return ""
	}
	return historyRowText(&s.scrollback.log, i)
}

// ScrollbackCell returns a cell from scrollback.
func (s *Screen) lockedScrollbackCell(i, x int) Cell {
	if i < 0 || i >= s.scrollback.Len() || x < 0 || x >= s.cols {
		return Cell{}
	}
	return historyCellFromLog(&s.scrollback.log, i, x)
}

// HistoryLen returns the number of rows available to a scrollback renderer.
func (s *Screen) lockedHistoryLen() int { return s.scrollback.Len() + s.rows }

// HistoryLine returns row i in history coordinates, where 0 is the oldest
// scrollback row and HistoryLen()-1 is the bottom visible row.
func (s *Screen) lockedHistoryLine(i int) string {
	if i < 0 || i >= s.lockedHistoryLen() {
		return ""
	}
	if i < s.scrollback.Len() {
		return historyRowText(&s.scrollback.log, i)
	}
	return s.lockedLine(i - s.scrollback.Len())
}

func appendRowText(dst []byte, r Row) []byte {
	last := rowLastCell(r)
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

func rowText(r Row) string {
	last := rowLastCell(r)
	var b strings.Builder
	if last >= 0 {
		b.Grow(last + 1)
	}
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
		for _, cr := range c.CombiningRunes() {
			b.WriteRune(cr)
		}
	}
	return b.String()
}

func (s *Screen) blankRow(style Style) Row {
	var cells []Cell
	if n := len(s.spare); n > 0 {
		cells = s.spare[n-1]
		s.spare = s.spare[:n-1]
		if len(cells) != s.cols {
			cells = nil
		}
	}
	if cells == nil {
		cells = make([]Cell, s.cols)
	}
	fillCellStyle(cells, style)
	return Row{Cells: cells, ID: newRowID(), Gen: s.nextGen(), Blank: true}
}

func (s *Screen) nextGen() uint64 {
	s.gen++
	return s.gen
}

// clearRow reuses r's storage for a blank row.
func (s *Screen) clearRow(r Row, style Style) Row {
	if len(r.Cells) != s.cols {
		r.Cells = make([]Cell, s.cols)
	}
	fillCellStyle(r.Cells, style)
	r.Wrapped = false
	r.Prompt = SemanticPromptNone
	r.Styled = false
	r.Blank = true
	r.ID = newRowID()
	r.Gen = s.nextGen()
	return r
}

func fillCellStyle(cells []Cell, style Style) {
	if len(cells) == 0 {
		return
	}
	if style == (Style{}) {
		if !cellfill.Zero(unsafe.Pointer(&cells[0]), len(cells), unsafe.Sizeof(Cell{})) {
			clear(cells)
		}
		return
	}
	tmpl := Cell{Style: style}
	if cellfill.Fill(unsafe.Pointer(&cells[0]), len(cells), unsafe.Sizeof(Cell{}), unsafe.Pointer(&tmpl)) {
		return
	}
	for i := range cells {
		cells[i] = Cell{Style: style}
	}
}

func (s *Screen) dropRow(row Row) { s.recycle(row.Cells) }

func (s *Screen) recycleUnbounded(cells []Cell) {
	if len(cells) == s.cols {
		s.spare = append(s.spare, cells)
	}
}

func (s *Screen) clearScrollback(keep bool) {
	// Compressed history owns its text and metadata, so there are no per-row
	// cell arrays to recycle. Resetting the log also avoids decoding every row.
	if keep {
		s.scrollback.Reset()
	} else {
		s.scrollback.Clear()
	}
	s.sbBytes = 0
}

func (s *Screen) releaseScrollback() {
	s.scrollback.Clear()
	s.sbBytes = 0
	s.spare = nil
}

func (s *Screen) scrollbackBytes() int {
	if s.maxScrollbackBytesSet {
		return s.sbBytes
	}
	total := 0
	for i := 0; i < s.scrollback.Len(); i++ {
		total += historyRowTextLen(&s.scrollback.log, i) + 1
	}
	return total
}

func (s *Screen) recycle(cells []Cell) {
	if len(cells) != s.cols || len(s.spare) >= s.rows {
		return
	}
	s.spare = append(s.spare, cells)
}

// eraseStyle is the style used for erased cells: the current background
// color (back-color erase).
func (s *Screen) eraseStyle() Style { return Style{BG: s.pen.BG} }

func (s *Screen) clampCursor() {
	if s.cursor.X < 0 {
		s.cursor.X = 0
	}
	if s.cursor.X >= s.cols {
		s.cursor.X = s.cols - 1
	}
	if s.cursor.Y < 0 {
		s.cursor.Y = 0
	}
	if s.cursor.Y >= s.rows {
		s.cursor.Y = s.rows - 1
	}
}

func (s *Screen) setCursor(x, y int) {
	s.breakCluster()
	s.markDirty(s.cursor.Y)
	s.cursor.X, s.cursor.Y = x, y
	s.markDirty(y)
	s.cursor.PendingWrap = false
	s.clampCursor()
}

func (s *Screen) carriageReturn(origin bool) {
	s.breakCluster()
	if origin || s.cursor.X >= s.left {
		s.cursor.X = s.left
	} else {
		s.cursor.X = 0
	}
	s.cursor.PendingWrap = false
}

// lineFeed moves down one line, scrolling at the bottom margin.
func (s *Screen) lineFeed() {
	s.breakCluster()
	s.cursor.PendingWrap = false
	lineID := uint64(0)
	if s.cursor.Y >= 0 && s.cursor.Y < len(s.lines) && s.lines[s.cursor.Y].Wrapped {
		lineID = s.lines[s.cursor.Y].ID
	}
	if s.cursor.Y == s.bottom {
		s.scrollUp(1)
	} else if s.cursor.Y < s.rows-1 {
		s.cursor.Y++
	}
	if lineID != 0 && s.cursor.Y >= 0 && s.cursor.Y < len(s.lines) {
		s.lines[s.cursor.Y].ID = lineID
	}
	if s.cursor.Semantic == SemanticPrompt || s.cursor.Semantic == SemanticInput {
		if s.cursor.Y >= 0 && s.cursor.Y < len(s.lines) {
			s.lines[s.cursor.Y].Prompt = SemanticPromptContinuation
		}
	}
}

// index is the DEC IND function.
func (s *Screen) index() { s.lineFeed() }

// reverseIndex moves up one line, scrolling at the top margin.
func (s *Screen) reverseIndex() {
	s.breakCluster()
	s.cursor.PendingWrap = false
	if s.scrollRect && (s.cursor.X < s.left || s.cursor.X > s.right) {
		return
	}
	if s.cursor.Y == s.top {
		s.scrollDown(1)
	} else if s.cursor.Y > 0 {
		s.cursor.Y--
	}
}

// nextLine is the DEC NEL function.
func (s *Screen) nextLine() {
	s.cursor.X = 0
	s.lineFeed()
}

func (s *Screen) tabForward(count int, tabs *Tabstops) {
	s.breakCluster()
	for ; count > 0; count-- {
		x := s.cursor.X + 1
		limit := s.right
		for x < limit && !tabs.Get(x) {
			x++
		}
		if x > limit {
			x = limit
		}
		s.cursor.X = x
	}
	s.cursor.PendingWrap = false
}

func (s *Screen) tabBackward(count int, tabs *Tabstops, limit int) {
	s.breakCluster()
	if limit < 0 {
		limit = 0
	}
	for ; count > 0; count-- {
		x := s.cursor.X
		if x <= limit {
			break
		}
		x--
		for x > limit && !tabs.Get(x) {
			x--
		}
		s.cursor.X = x
	}
}

// print draws r at the cursor, handling wide characters, combining marks,
// wrapping and insert mode.
func (s *Screen) print(r rune, opt printOptions) {
	// C0 and C1 controls are never drawn.
	if r < 0x20 || (r >= 0x7f && r < 0xa0) {
		return
	}
	r = s.mapPrintCharset(r)
	// Grapheme clustering: ZWJ joins the next rune into the current cell,
	// regional indicators pair into flags, and emoji modifiers extend the
	// preceding emoji.
	if s.printExtendNext(r, opt) {
		return
	}
	if s.printEmojiModifier(r, opt) {
		return
	}
	if s.printRegionalIndicator(r) {
		return
	}
	w := runeWidth(r)
	if s.printVariation(r, opt) {
		return
	}
	if w == 0 {
		s.combine(r)
		if r == 0x200d {
			s.extendNext = opt.grapheme
		}
		return
	}
	s.resolvePendingWrap(opt)
	if opt.insert {
		s.insertChars(w)
	}
	if w == 2 && s.cursor.X >= s.cols-1 {
		if s.fitWide(opt) {
			return
		}
	}
	s.clearWideAt(s.cursor.X, s.cursor.Y)
	if w == 2 {
		s.clearWideAt(s.cursor.X+1, s.cursor.Y)
	}
	cell := Cell{Rune: r, Style: s.pen, Link: opt.link, Wide: w == 2, Semantic: s.cursor.Semantic, Protected: s.cursor.Protected}
	s.lines[s.cursor.Y].Blank = false
	s.markDirty(s.cursor.Y)
	if !s.pen.IsDefault() {
		s.lines[s.cursor.Y].Styled = true
	}
	s.lines[s.cursor.Y].Cells[s.cursor.X] = cell
	if w == 2 {
		s.lines[s.cursor.Y].Cells[s.cursor.X+1] = Cell{Style: s.pen, Link: opt.link, Cont: true}
		s.lines[s.cursor.Y].HasWide = true
	}
	s.lastRune = r
	s.cursor.X += w
	if s.cursor.X >= s.cols {
		s.cursor.X = s.cols - 1
		s.cursor.PendingWrap = true
	}
}

func (s *Screen) mapPrintCharset(r rune) rune {
	if s.ss != 0 {
		r = s.charsets[s.ss].Map(r)
		s.ss = 0
		return r
	}
	if r < 0x80 {
		return s.charsets[s.gl].Map(r)
	}
	return r
}

func (s *Screen) printExtendNext(r rune, opt printOptions) bool {
	if !s.extendNext || !opt.grapheme {
		return false
	}
	if r == 0x200d {
		s.combine(r)
		return true
	}
	if r >= 0x20 {
		if c := s.lastCellPtr(); c != nil {
			c.AppendCombining(r)
			if !c.Wide && isDevanagariConsonant(r) && hasViramaZWJ(c) {
				s.widenLastBare()
			}
			s.extendNext = false
			s.lastRI = false
			return true
		}
	}
	s.extendNext = false
	return false
}

func (s *Screen) printEmojiModifier(r rune, opt printOptions) bool {
	if !isEmojiModifier(r) {
		return false
	}
	c := s.lastCellPtr()
	if c == nil || !isEmojiModifierBase(c.Rune) {
		return false
	}
	if !opt.autowrap && s.cursor.X == s.cols-1 {
		s.cursor.PendingWrap = true
		s.lastRI = false
		return true
	}
	if !c.Wide {
		s.widenLastWith(r)
		s.lastRI = false
		return true
	}
	c.AppendCombining(r)
	s.lastRI = false
	return true
}

func (s *Screen) printRegionalIndicator(r rune) bool {
	if !isRegionalIndicator(r) {
		s.lastRI = false
		return false
	}
	if s.lastRI {
		if c := s.lastCellPtr(); c != nil {
			c.AppendCombining(r)
			s.lastRI = false
			return true
		}
	}
	s.lastRI = true
	return false
}

func (s *Screen) printVariation(r rune, opt printOptions) bool {
	if !opt.grapheme {
		return false
	}
	switch r {
	case 0xFE0E:
		s.narrowLast()
		return true
	case 0xFE0F:
		if !opt.autowrap && s.cursor.X == s.cols-1 {
			s.cursor.PendingWrap = true
			return true
		}
		if !s.widenLast() {
			s.appendVS16Wide()
		}
		return true
	}
	return false
}

func (s *Screen) resolvePendingWrap(opt printOptions) {
	if s.cursor.PendingWrap && !opt.autowrap {
		s.cursor.PendingWrap = false
	}
	if s.cursor.PendingWrap && opt.autowrap {
		s.lines[s.cursor.Y].Wrapped = true
		s.cursor.X = 0
		s.cursor.PendingWrap = false
		s.lineFeed()
	}
}

func (s *Screen) fitWide(opt printOptions) bool {
	if opt.autowrap && s.cols >= 2 {
		// The wide character does not fit on this row. Leave a spacer
		// head in the final cell, then wrap to the next row.
		s.lines[s.cursor.Y].Cells[s.cols-1] = Cell{Style: s.pen, Link: opt.link, Cont: true}
		s.lines[s.cursor.Y].Blank = false
		s.lines[s.cursor.Y].HasWide = true
		s.cursor.X = 0
		s.cursor.PendingWrap = false
		s.lines[s.cursor.Y].Wrapped = true
		s.lineFeed()
		return false
	}
	if s.cols < 2 {
		s.cursor.X = 0
		s.cursor.PendingWrap = opt.autowrap
		return true
	}
	s.cursor.X = s.cols - 2
	return false
}

// lastCellPtr returns the cell a combining or joined rune belongs to.
func (s *Screen) lastCellPtr() *Cell {
	x, y := s.cursor.X, s.cursor.Y
	if s.cursor.PendingWrap {
		x = s.cols - 1
	} else if s.cursor.X == s.cols-1 && s.lines[y].Cells[s.cursor.X].Rune != 0 {
		x = s.cursor.X
	} else {
		x--
		if x < 0 {
			x = 0
			if y > 0 && s.lines[y-1].Wrapped {
				y--
				x = s.cols - 1
			}
		}
	}
	if y < 0 || y >= s.rows || x < 0 || x >= s.cols {
		return nil
	}
	c := &s.lines[y].Cells[x]
	if c.Cont {
		if x == 0 {
			return nil
		}
		c = &s.lines[y].Cells[x-1]
	}
	return c
}

// asciiSpanSafe reports whether replacing n cells at x with ASCII can skip
// per-cell wide/continuation checks. A non-positive width always takes the
// scalar path so callers can rely on data being present.
func asciiSpanSafe(row *Row, x, n int) bool {
	if n <= 0 {
		return false
	}
	if !row.HasWide {
		return true
	}
	for i := range n {
		c := row.Cells[x+i]
		if c.Wide || c.Cont {
			return false
		}
	}
	return true
}

// printASCII draws a run of printable ASCII. The caller must ensure the
// active charset is ASCII, insert mode is off, and no grapheme cluster is
// pending.
func (s *Screen) printASCII(data []byte, opt printOptions) {
	s.extendNext = false
	s.lastRI = false
	freshBlank := false
	tmpl := Cell{Style: s.pen, Link: opt.link, Semantic: s.cursor.Semantic, Protected: s.cursor.Protected}
	plainBlank := tmpl == (Cell{Style: s.eraseStyle()})
	styled := !s.pen.IsDefault()
	for len(data) > 0 {
		if s.cursor.PendingWrap && !opt.autowrap {
			s.cursor.PendingWrap = false
		}
		if s.cursor.PendingWrap && opt.autowrap {
			s.lines[s.cursor.Y].Wrapped = true
			s.cursor.X = 0
			s.cursor.PendingWrap = false
			// A full-screen scroll clears the new bottom row with eraseStyle.
			// If that blank exactly matches the template we are about to
			// write, only the Rune field needs storing for this row.
			scrolled := s.cursor.Y == s.bottom &&
				!(s.scrollRect && (s.left > 0 || s.right < s.cols-1))
			s.lineFeed()
			freshBlank = scrolled && s.cursor.Y == s.bottom && plainBlank
		}
		x, y := s.cursor.X, s.cursor.Y
		row := &s.lines[y]
		if styled {
			row.Styled = true
		}

		// Fast path: write a whole row segment at once when no wide cell can
		// be overwritten and no pending wrap is active.
		n := len(data)
		if rem := s.cols - x; n > rem {
			n = rem
		}
		safe := asciiSpanSafe(row, x, n)
		if safe {
			cells := row.Cells[x : x+n]
			// freshBlank means the cells still equal the blank template that
			// the scroll wrote, so only the Rune field differs from it.
			if freshBlank {
				if !cellfill.FillASCIIRunes(unsafe.Pointer(&cells[0]), n, unsafe.Sizeof(Cell{}), &data[0]) {
					freshBlank = false
				}
			}
			if !freshBlank && !cellfill.FillASCII(unsafe.Pointer(&cells[0]), n, unsafe.Sizeof(Cell{}), unsafe.Pointer(&tmpl), &data[0]) {
				for i := range cells {
					cells[i] = tmpl
					cells[i].Rune = rune(data[i])
				}
			}
			row.Blank = false
			s.markDirty(s.cursor.Y)
			s.cursor.X += n
			s.lastRune = rune(data[n-1])
			data = data[n:]
			if s.cursor.X >= s.cols {
				s.cursor.X = s.cols - 1
				s.cursor.PendingWrap = true
			}
			continue
		}

		b := data[0]
		if c := row.Cells[x]; c.Wide || c.Cont {
			s.clearWideAt(x, y)
			row = &s.lines[y]
		}
		row.Cells[x] = Cell{Rune: rune(b), Style: s.pen, Link: opt.link, Semantic: s.cursor.Semantic, Protected: s.cursor.Protected}
		row.Blank = false
		s.markDirty(s.cursor.Y)
		s.lastRune = rune(b)
		data = data[1:]
		s.cursor.X++
		if s.cursor.X >= s.cols {
			s.cursor.X = s.cols - 1
			s.cursor.PendingWrap = opt.autowrap
		}
	}
}

// combine appends a zero-width rune to the previously drawn cell.
const maxGraphemeLen = 8

func (s *Screen) combine(r rune) {
	if c := s.lastCellPtr(); c != nil && c.Combining.Len() < MaxGraphemeLen {
		c.AppendCombining(r)
	}
}

// widenLast upgrades the preceding narrow cell to a wide cell when VS16
// requests emoji presentation.
func (s *Screen) widenLast() bool { return s.widenLastWith(0xFE0F) }

func (s *Screen) widenLastWith(sel rune) bool { return s.widenLastSel(sel, true) }

func (s *Screen) widenLastBare() bool { return s.widenLastSel(0, false) }

func (s *Screen) widenLastSel(sel rune, appendSel bool) bool {
	if s.cursor.PendingWrap && s.cols >= 2 && s.cursor.X == s.cols-1 {
		row := &s.lines[s.cursor.Y]
		old := row.Cells[s.cursor.X]
		if old.Rune != 0 && !old.Cont && !old.Wide {
			row.Cells[s.cursor.X] = Cell{Style: old.Style, Link: old.Link, Cont: true}
			row.HasWide = true
			row.Wrapped = true
			s.cursor.X = 0
			s.cursor.PendingWrap = false
			s.lineFeed()
			newRow := &s.lines[s.cursor.Y]
			old.Wide = true
			if appendSel {
				old.AppendCombining(sel)
			}
			newRow.Cells[0] = old
			newRow.Cells[1] = Cell{Style: old.Style, Link: old.Link, Cont: true}
			newRow.HasWide = true
			s.cursor.X = 2
			if s.cursor.X >= s.cols {
				s.cursor.X = s.cols - 1
				s.cursor.PendingWrap = true
			}
			return true
		}
	}
	x, y := s.cursor.X-1, s.cursor.Y
	if s.cursor.PendingWrap {
		x = s.cursor.X
	}
	if x < 0 || y < 0 || y >= s.rows || x >= s.cols {
		return false
	}
	row := &s.lines[y]
	if row.Cells[x].Wide || row.Cells[x].Cont || row.Cells[x].Rune == 0 {
		return false
	}
	if appendSel && !isEmojiPresentationBase(row.Cells[x].Rune) {
		return false
	}
	if x+1 > s.right {
		return false
	}
	copy(row.Cells[x+2:s.right+1], row.Cells[x+1:s.right])
	row.Cells[x+1] = Cell{Style: s.pen, Cont: true}
	row.Cells[x].Wide = true
	row.HasWide = true
	if appendSel {
		row.Cells[x].AppendCombining(sel)
	}
	s.cursor.X = x + 2
	s.cursor.PendingWrap = false
	if s.cursor.X >= s.cols {
		s.cursor.X = s.cols - 1
		s.cursor.PendingWrap = true
	}
	return true
}

// narrowLast applies VS15 to the preceding cell, making a wide grapheme
// narrow and reclaiming its spacer tail.
func (s *Screen) narrowLast() bool {
	x, y := s.cursor.X, s.cursor.Y
	if x < 0 || y < 0 || y >= s.rows || x >= s.cols {
		return false
	}
	row := &s.lines[y]
	atCursor := !row.Cells[x].Cont && row.Cells[x].Rune != 0
	if !atCursor {
		x--
	}
	if x < 0 {
		return false
	}
	if row.Cells[x].Cont && x > 0 {
		x--
	}
	c := row.Cells[x]
	if c.Cont || c.Rune == 0 || !isVS15Base(c.Rune) {
		return false
	}
	c.AppendCombining(0xFE0E)
	if c.Wide {
		if x < s.right {
			copy(row.Cells[x+1:s.right+1], row.Cells[x+2:s.right+1])
			row.Cells[s.right] = Cell{Style: s.eraseStyle()}
		} else if x+1 < s.cols {
			row.Cells[x+1] = Cell{Style: s.eraseStyle()}
		}
		c.Wide = false
		if s.cursor.X > 0 && !atCursor && !s.cursor.PendingWrap {
			s.cursor.X--
		}
	}
	row.Cells[x] = c
	s.cursor.PendingWrap = false
	return true
}

func isDevanagariConsonant(r rune) bool {
	return r >= 0x0915 && r <= 0x0939 || r >= 0x0958 && r <= 0x095f
}

func hasViramaZWJ(c *Cell) bool {
	virama, zwj := false, false
	for _, r := range c.CombiningRunes() {
		if r == 0x094d {
			virama = true
		}
		if r == 0x200d {
			zwj = true
		}
	}
	return virama && zwj
}

func isEmojiPresentationBase(r rune) bool {
	if r == '#' || r == '*' || (r >= '0' && r <= '9') {
		return true
	}
	return r >= 0x1f000 || (r >= 0x2300 && r <= 0x27bf)
}

func isVS15Base(r rune) bool {
	if r == '#' || r == '*' || (r >= '0' && r <= '9') {
		return true
	}
	return r >= 0x2300 && r <= 0x27bf
}

func (s *Screen) appendVS16Wide() bool {
	x, y := s.cursor.X-1, s.cursor.Y
	if s.cursor.PendingWrap {
		x = s.cursor.X
	}
	if x < 0 || y < 0 || y >= s.rows || x >= s.cols {
		return false
	}
	row := &s.lines[y]
	if row.Cells[x].Cont && x > 0 {
		x--
	}
	c := row.Cells[x]
	if !c.Wide || !isEmojiPresentationBase(c.Rune) {
		return false
	}
	c.AppendCombining(0xFE0F)
	row.Cells[x] = c
	return true
}

func isEmojiModifier(r rune) bool { return r >= 0x1f3fb && r <= 0x1f3ff }

func isEmojiModifierBase(r rune) bool {
	if r >= 0x1f000 {
		return true
	}
	switch r {
	case 0x261d, 0x26f9, 0x270c, 0x270d:
		return true
	}
	return false
}

func isRegionalIndicator(r rune) bool { return r >= 0x1f1e6 && r <= 0x1f1ff }

func (s *Screen) rectScrollUp(top, n int) {
	bottom := s.bottom
	if top < s.top {
		top = s.top
	}
	if n > bottom-top+1 {
		n = bottom - top + 1
	}
	if n <= 0 {
		return
	}
	for y := top; y <= bottom-n; y++ {
		copy(s.lines[y].Cells[s.left:s.right+1], s.lines[y+n].Cells[s.left:s.right+1])
		s.normalizeRow(y)
	}
	style := s.eraseStyle()
	for y := bottom - n + 1; y <= bottom; y++ {
		for x := s.left; x <= s.right; x++ {
			s.lines[y].Cells[x] = Cell{Style: style}
		}
		s.normalizeRow(y)
	}
}

func (s *Screen) rectScrollDown(top, n int) {
	bottom := s.bottom
	if top < s.top {
		top = s.top
	}
	if n > bottom-top+1 {
		n = bottom - top + 1
	}
	if n <= 0 {
		return
	}
	for y := bottom; y >= top+n; y-- {
		copy(s.lines[y].Cells[s.left:s.right+1], s.lines[y-n].Cells[s.left:s.right+1])
		s.normalizeRow(y)
	}
	style := s.eraseStyle()
	for y := top; y < top+n; y++ {
		for x := s.left; x <= s.right; x++ {
			s.lines[y].Cells[x] = Cell{Style: style}
		}
		s.normalizeRow(y)
	}
}

func (s *Screen) breakCluster() {
	s.extendNext = false
	s.lastRI = false
}

// clearWideAt erases the wide character (and its continuation) occupying x,y.
func (s *Screen) clearWideAt(x, y int) {
	if x < 0 || x >= s.cols || y < 0 || y >= s.rows {
		return
	}
	row := &s.lines[y]
	blank := Cell{Style: s.eraseStyle()}
	c := row.Cells[x]
	switch {
	case c.Cont:
		row.Cells[x] = blank
		if x > 0 {
			row.Cells[x-1] = blank
		}
	case c.Wide:
		row.Cells[x] = blank
		if x+1 < s.cols {
			row.Cells[x+1] = blank
		}
	}
}

// clearCells erases columns [x0, x1] on row y, expanding to whole wide
// characters at the boundaries.
func (s *Screen) clearCells(y, x0, x1 int, style Style) {
	if y < 0 || y >= s.rows {
		return
	}
	if x0 < 0 {
		x0 = 0
	}
	if x1 >= s.cols {
		x1 = s.cols - 1
	}
	if x0 > x1 {
		return
	}
	row := &s.lines[y]
	if row.Cells[x0].Cont && x0 > 0 {
		x0--
	}
	if row.Cells[x1].Wide && x1+1 < s.cols {
		x1++
	}
	if style == (Style{}) {
		clear(row.Cells[x0 : x1+1])
		return
	}
	for i := x0; i <= x1; i++ {
		row.Cells[i] = Cell{Style: style}
	}
}

func (s *Screen) eraseLine(mode int, style Style) { s.eraseLineForce(mode, style, false) }

// EraseLine erases a line, optionally respecting protected cells in DEC mode.
func (s *Screen) lockedEraseLine(mode int, style Style, force bool) {
	s.eraseLineForce(mode, style, force)
}

func (s *Screen) eraseLineForce(mode int, style Style, force bool) {
	y := s.cursor.Y
	s.markDirty(y)
	switch mode {
	case 0:
		s.clearCellsEraseForce(y, s.cursor.X, s.cols-1, style, force)
	case 1:
		s.clearCellsEraseForce(y, 0, s.cursor.X, style, force)
	case 2:
		s.clearCellsEraseForce(y, 0, s.cols-1, style, force)
	}
	if mode != 1 {
		s.lines[y].Wrapped = false
	}
	if mode == 2 && (force || s.protectedMode != ProtectedISO) {
		s.lines[y].Blank = style == (Style{})
	} else {
		s.syncBlank(y)
	}
	s.cursor.PendingWrap = false
}

func (s *Screen) eraseDisplay(mode int, style Style) { s.eraseDisplayForce(mode, style, false) }

// EraseDisplay erases the display, optionally respecting protected cells in DEC mode.
func (s *Screen) lockedEraseDisplay(mode int, style Style, force bool) {
	s.eraseDisplayForce(mode, style, force)
}

func (s *Screen) eraseDisplayForce(mode int, style Style, force bool) {
	switch mode {
	case 0:
		s.eraseLineForce(0, style, force)
		for y := s.cursor.Y + 1; y < s.rows; y++ {
			if !s.lines[y].Blank || !style.IsDefault() {
				s.markDirty(y)
			}
			s.clearCellsEraseForce(y, 0, s.cols-1, style, force)
			s.blankAfterErase(y, style, force)
			s.lines[y].Wrapped = false
		}
	case 1:
		for y := 0; y < s.cursor.Y; y++ {
			if !s.lines[y].Blank || !style.IsDefault() {
				s.markDirty(y)
			}
			s.clearCellsEraseForce(y, 0, s.cols-1, style, force)
			s.blankAfterErase(y, style, force)
			s.lines[y].Wrapped = false
		}
		s.eraseLineForce(1, style, force)
	case 2:
		for y := 0; y < s.rows; y++ {
			if !s.lines[y].Blank || !style.IsDefault() {
				s.markDirty(y)
			}
			s.clearCellsEraseForce(y, 0, s.cols-1, style, force)
			s.blankAfterErase(y, style, force)
			s.lines[y].Wrapped = false
		}
	case 3:
		s.clearScrollback(true)
	}
}

func (s *Screen) eraseChars(n int) { s.eraseCharsForce(n, false) }

// EraseChars erases n characters, optionally respecting protected cells.
func (s *Screen) lockedEraseChars(n int, force bool) { s.eraseCharsForce(n, force) }

func (s *Screen) eraseCharsForce(n int, force bool) {
	if n < 1 {
		return
	}
	if s.cursor.X == 0 && s.cursor.Y > 0 && s.lines[s.cursor.Y].Cells[0].Wide && s.lines[s.cursor.Y-1].Wrapped && s.lines[s.cursor.Y-1].Cells[s.cols-1].Cont {
		s.lines[s.cursor.Y-1].Cells[s.cols-1] = Cell{Style: s.eraseStyle()}
		s.lines[s.cursor.Y-1].Wrapped = false
		s.markDirty(s.cursor.Y - 1)
	}
	if n > s.cols-s.cursor.X {
		n = s.cols - s.cursor.X
	}
	end := s.cursor.X + n - 1
	if end+1 < s.cols && s.lines[s.cursor.Y].Cells[end].Wide {
		end++
	}
	s.markDirty(s.cursor.Y)
	s.clearCellsEraseForce(s.cursor.Y, s.cursor.X, end, s.eraseStyle(), force)
	s.syncBlank(s.cursor.Y)
	s.lines[s.cursor.Y].Wrapped = false
	s.cursor.PendingWrap = false
}

func (s *Screen) insertChars(n int) {
	if n < 1 {
		return
	}
	if s.cursor.X < s.left || s.cursor.X > s.right {
		s.cursor.PendingWrap = false
		return
	}
	if n > s.right-s.cursor.X+1 {
		n = s.right - s.cursor.X + 1
	}
	for x := s.cursor.X; x <= s.right; x++ {
		c := s.lines[s.cursor.Y].Cells[x]
		if c.Wide {
			s.clearWideAt(x, s.cursor.Y)
		} else if c.Cont && x > 0 {
			s.clearWideAt(x-1, s.cursor.Y)
		}
	}
	row := &s.lines[s.cursor.Y]
	copy(row.Cells[s.cursor.X+n:s.right+1], row.Cells[s.cursor.X:s.right+1-n])
	s.clearCells(s.cursor.Y, s.cursor.X, s.cursor.X+n-1, s.eraseStyle())
	s.normalizeRow(s.cursor.Y)
}

func (s *Screen) deleteChars(n int) {
	if n < 1 {
		return
	}
	if s.cursor.X < s.left || s.cursor.X > s.right {
		return
	}
	if n > s.right-s.cursor.X+1 {
		n = s.right - s.cursor.X + 1
	}
	if c := s.lines[s.cursor.Y].Cells[s.cursor.X]; c.Wide {
		s.clearWideAt(s.cursor.X, s.cursor.Y)
	} else if c.Cont && s.cursor.X > 0 {
		s.clearWideAt(s.cursor.X-1, s.cursor.Y)
	}
	if s.cursor.X == 1 && s.cursor.Y > 0 && s.lines[s.cursor.Y-1].Wrapped && s.lines[s.cursor.Y-1].Cells[s.cols-1].Cont {
		s.lines[s.cursor.Y-1].Cells[s.cols-1] = Cell{Style: s.eraseStyle()}
		s.lines[s.cursor.Y-1].Wrapped = false
		s.markDirty(s.cursor.Y - 1)
	}
	s.markDirty(s.cursor.Y)
	row := &s.lines[s.cursor.Y]
	copy(row.Cells[s.cursor.X:s.right+1-n], row.Cells[s.cursor.X+n:s.right+1])
	s.clearCells(s.cursor.Y, s.right-n+1, s.right, s.eraseStyle())
	s.normalizeRow(s.cursor.Y)
	row.Wrapped = false
	s.cursor.PendingWrap = false
}

func (s *Screen) insertLines(n int) {
	if n < 1 {
		return
	}
	y := s.cursor.Y
	if y < s.top || y > s.bottom {
		return
	}
	if n > s.bottom-y+1 {
		n = s.bottom - y + 1
	}
	if s.cursor.PendingWrap {
		s.cursor.X = 0
	}
	s.cursor.PendingWrap = false
	if s.scrollRect && (s.left > 0 || s.right < s.cols-1) {
		s.rectScrollDown(y, n)
		for yy := y; yy <= s.bottom; yy++ {
			s.markDirty(yy)
		}
		return
	}
	copy(s.lines[y+n:s.bottom+1], s.lines[y:s.bottom+1-n])
	for i := 0; i < n; i++ {
		s.lines[y+i] = s.blankRow(s.eraseStyle())
	}
	for yy := y; yy <= s.bottom; yy++ {
		s.markDirty(yy)
	}
}

func (s *Screen) deleteLines(n int) {
	if n < 1 {
		return
	}
	y := s.cursor.Y
	if y < s.top || y > s.bottom {
		return
	}
	if n > s.bottom-y+1 {
		n = s.bottom - y + 1
	}
	if s.cursor.PendingWrap {
		s.cursor.X = 0
	}
	s.cursor.PendingWrap = false
	if s.scrollRect && (s.left > 0 || s.right < s.cols-1) {
		s.rectScrollUp(y, n)
		for yy := y; yy <= s.bottom; yy++ {
			s.markDirty(yy)
		}
		return
	}
	copy(s.lines[y:s.bottom+1-n], s.lines[y+n:s.bottom+1])
	for i := 0; i < n; i++ {
		s.lines[s.bottom-i] = s.blankRow(s.eraseStyle())
	}
	for yy := y; yy <= s.bottom-n; yy++ {
		if s.lines[yy].Wrapped && (yy+n+1 > s.bottom || yy+n+1 < y) {
			s.lines[yy].Wrapped = false
		}
		s.markDirty(yy)
	}
	for yy := s.bottom - n + 1; yy <= s.bottom; yy++ {
		if yy >= y {
			s.markDirty(yy)
		}
	}
}

// ClearRows blanks active rows top through bottom without removing them.
func (s *Screen) lockedClearRows(top, bottom int) {
	if top < 0 {
		top = 0
	}
	if bottom >= s.rows {
		bottom = s.rows - 1
	}
	for y := top; y <= bottom; y++ {
		s.lines[y] = s.clearRow(s.lines[y], s.eraseStyle())
		s.markDirty(y)
	}
}

// EraseActive removes active rows 0 through y, shifting the remaining rows
// up and leaving blank rows at the bottom.
func (s *Screen) lockedEraseActive(y int) {
	if y < 0 {
		y = 0
	}
	if y >= s.rows {
		y = s.rows - 1
	}
	n := y + 1
	if n >= s.rows {
		n = s.rows
	}
	copy(s.lines[:s.rows-n], s.lines[n:s.rows])
	for i := s.rows - n; i < s.rows; i++ {
		s.lines[i] = s.blankRow(s.eraseStyle())
	}
	for y := 0; y < s.rows; y++ {
		s.markDirty(y)
	}
	s.cursor.Y -= n
	if s.cursor.Y < 0 {
		s.cursor.Y = 0
	}
	s.cursor.PendingWrap = false
	s.clampCursor()
}

// ScrollClear moves all non-blank active rows into scrollback, clears the
// active screen, and returns the cursor to the top-left.
func (s *Screen) lockedScrollClear() {
	if s.maxScrollback > 0 {
		for i := range s.lines {
			if !s.lines[i].Blank {
				s.pushScrollback(s.lines[i])
			}
		}
	}
	for i := range s.lines {
		s.lines[i] = s.blankRow(s.eraseStyle())
	}
	s.cursor.X, s.cursor.Y = 0, 0
	s.cursor.PendingWrap = false
}

// BackIndex moves the cursor left. At the left margin it shifts the
// scrolling region's columns right, inserting a blank column.
func (s *Screen) lockedBackIndex() {
	s.cursor.PendingWrap = false
	if s.cursor.X > s.left {
		s.cursor.X--
		return
	}
	if s.cursor.X < s.left {
		if s.cursor.X > 0 {
			s.cursor.X--
		}
		return
	}
	s.insertColumn(s.left, s.right)
}

// ForwardIndex moves the cursor right. At the right margin it shifts the
// scrolling region's columns left, deleting the leftmost column.
func (s *Screen) lockedForwardIndex() {
	s.cursor.PendingWrap = false
	if s.cursor.X < s.right {
		if s.cursor.X < s.cols-1 {
			s.cursor.X++
		}
		return
	}
	if s.cursor.X > s.right {
		if s.cursor.X < s.cols-1 {
			s.cursor.X++
		}
		return
	}
	s.deleteColumn(s.left, s.right)
}

// InsertColumns inserts n blank columns at the cursor within the
// left/right margins for every row in the scrolling region.
func (s *Screen) lockedInsertColumns(n int) {
	if s.cursor.Y < s.top || s.cursor.Y > s.bottom || s.cursor.X < s.left || s.cursor.X > s.right {
		return
	}
	if n < 1 {
		n = 1
	}
	if max := s.right - s.cursor.X + 1; n > max {
		n = max
	}
	for y := s.top; y <= s.bottom && y < s.rows; y++ {
		row := &s.lines[y]
		copy(row.Cells[s.cursor.X+n:s.right+1], row.Cells[s.cursor.X:s.right+1-n])
		for x := s.cursor.X; x < s.cursor.X+n; x++ {
			row.Cells[x] = Cell{Style: s.eraseStyle()}
		}
		s.normalizeRow(y)
	}
}

// DeleteColumns deletes n columns at the cursor across the scrolling region.
func (s *Screen) lockedDeleteColumns(n int) {
	if s.cursor.Y < s.top || s.cursor.Y > s.bottom || s.cursor.X < s.left || s.cursor.X > s.right {
		return
	}
	if n < 1 {
		n = 1
	}
	if max := s.right - s.cursor.X + 1; n > max {
		n = max
	}
	for y := s.top; y <= s.bottom && y < s.rows; y++ {
		row := &s.lines[y]
		copy(row.Cells[s.cursor.X:s.right+1-n], row.Cells[s.cursor.X+n:s.right+1])
		for x := s.right - n + 1; x <= s.right; x++ {
			row.Cells[x] = Cell{Style: s.eraseStyle()}
		}
		s.normalizeRow(y)
	}
}

func (s *Screen) insertColumn(left, right int) {
	for y := s.top; y <= s.bottom && y < s.rows; y++ {
		row := &s.lines[y]
		copy(row.Cells[left+1:right+1], row.Cells[left:right])
		row.Cells[left] = Cell{Style: s.eraseStyle()}
		s.normalizeRow(y)
	}
}

func (s *Screen) deleteColumn(left, right int) {
	for y := s.top; y <= s.bottom && y < s.rows; y++ {
		row := &s.lines[y]
		copy(row.Cells[left:right], row.Cells[left+1:right+1])
		row.Cells[right] = Cell{Style: s.eraseStyle()}
		s.normalizeRow(y)
	}
}

// CursorScrollRegionUp scrolls rows top..bottom up one row, leaving the
// cursor in place on the new blank bottom row. Rows below bottom are
// unchanged and nothing enters scrollback.
func (s *Screen) lockedCursorScrollRegionUp(bottom int) {
	top := s.top
	if top < 0 {
		top = 0
	}
	if bottom < top {
		return
	}
	if bottom >= s.rows {
		bottom = s.rows - 1
	}
	if top >= bottom {
		return
	}
	copy(s.lines[top:bottom], s.lines[top+1:bottom+1])
	s.lines[bottom] = s.blankRow(s.eraseStyle())
	for y := top; y <= bottom; y++ {
		s.markDirty(y)
	}
}

// CursorScrollAbove scrolls the active area at and above the cursor by one
// row, leaving rows below the cursor in place.
func (s *Screen) lockedCursorScrollAbove() {
	if s.cursor.Y == s.rows-1 {
		s.scrollUp(1)
		return
	}
	if s.maxScrollback > 0 {
		s.pushScrollback(s.lines[0])
	}
	copy(s.lines[0:], s.lines[1:])
	s.lines[s.rows-1] = s.blankRow(s.eraseStyle())
	s.cursor.Y--
	if s.cursor.Y < 0 {
		s.cursor.Y = 0
	}
	at := s.cursor.Y + 1
	if at >= s.rows {
		return
	}
	copy(s.lines[at+1:], s.lines[at:s.rows-1])
	s.lines[at] = s.blankRow(s.eraseStyle())
}

// scrollUp scrolls the scrolling region up by n rows, adding blank rows at
// the bottom and pushing rows into scrollback when the region is the whole
// screen.
func (s *Screen) scrollUp(n int) {
	s.pageSerial++
	if s.scrollRect && (s.left > 0 || s.right < s.cols-1) {
		s.rectScrollUp(s.top, n)
		return
	}
	style := s.eraseStyle()
	for ; n > 0; n-- {
		if s.top == 0 && s.bottom == s.rows-1 {
			if s.maxScrollback > 0 {
				s.pushScrollback(s.lines[0])
				copy(s.lines[0:], s.lines[1:])
				s.lines[s.rows-1] = s.blankRow(style)
			} else {
				row := s.lines[0]
				copy(s.lines[0:], s.lines[1:])
				s.lines[s.rows-1] = s.clearRow(row, style)
			}
		} else {
			row := s.lines[s.top]
			if s.top == 0 && s.maxScrollback > 0 {
				s.pushScrollback(row)
			}
			copy(s.lines[s.top:], s.lines[s.top+1:s.bottom+1])
			s.lines[s.bottom] = s.clearRow(row, style)
		}
	}
}

// scrollDown scrolls the scrolling region down by n rows.
func (s *Screen) scrollDown(n int) {
	if s.scrollRect && (s.left > 0 || s.right < s.cols-1) {
		s.rectScrollDown(s.top, n)
		return
	}
	style := s.eraseStyle()
	for ; n > 0; n-- {
		if s.top == 0 && s.bottom == s.rows-1 {
			row := s.lines[s.rows-1]
			copy(s.lines[1:], s.lines[:s.rows-1])
			s.lines[0] = s.clearRow(row, style)
		} else {
			row := s.lines[s.bottom]
			copy(s.lines[s.top+1:s.bottom+1], s.lines[s.top:s.bottom])
			s.lines[s.top] = s.clearRow(row, style)
		}
	}
}

// normalizeRow removes half of a wide character left behind by destructive
// line editing.
func (s *Screen) normalizeRow(y int) {
	if y < 0 || y >= s.rows {
		return
	}
	row := &s.lines[y]
	for i := 0; i < s.cols; i++ {
		c := row.Cells[i]
		if c.Cont && (i == 0 || !row.Cells[i-1].Wide) {
			row.Cells[i] = Cell{Style: c.Style}
		}
		if c.Wide && (i+1 >= s.cols || !row.Cells[i+1].Cont) {
			row.Cells[i] = Cell{Style: c.Style}
		}
	}
}

func (s *Screen) pushScrollback(r Row) {
	if s.maxScrollback <= 0 {
		return
	}
	track := s.maxScrollbackBytesSet
	if track && s.scrollback.Len() >= s.maxScrollback {
		s.sbBytes -= historyRowTextLen(&s.scrollback.log, 0) + 1
	}
	// The encoded row no longer needs its dense cells: text and metadata now
	// live in the log. Recycle this row's slice for the next blank row instead
	// of allocating a new one on every line.
	s.recycle(r.Cells)
	if ev, evicted := s.scrollback.Push(r, s.maxScrollback); evicted {
		s.recycle(ev.Cells)
	}
	if track {
		s.sbBytes += rowByteLen(r)
		s.trimScrollbackBytes()
	}
}

func rowByteLen(r Row) int {
	last := rowLastCell(r)
	n := 0
	for i := 0; i <= last; i++ {
		c := r.Cells[i]
		if c.Cont {
			continue
		}
		if c.Rune == 0 {
			n++
			continue
		}
		n += utf8.RuneLen(c.Rune)
		for _, cr := range c.CombiningRunes() {
			n += utf8.RuneLen(cr)
		}
	}
	return n + 1
}

func rowLastCell(r Row) int {
	last := len(r.Cells) - 1
	for last >= 0 {
		c := r.Cells[last]
		if c.Cont {
			last--
			continue
		}
		if !c.IsBlank() {
			break
		}
		last--
	}
	return last
}

// rebuildScrollbackBytes recomputes the cached scrollback byte count.
func (s *Screen) rebuildScrollbackBytes() {
	total := 0
	for i := 0; i < s.scrollback.Len(); i++ {
		total += historyRowTextLen(&s.scrollback.log, i) + 1
	}
	s.sbBytes = total
}

func (s *Screen) trimScrollbackBytes() {
	if !s.maxScrollbackBytesSet {
		return
	}
	for s.sbBytes > s.maxScrollbackBytes && s.scrollback.Len() > 0 {
		s.sbBytes -= historyRowTextLen(&s.scrollback.log, 0) + 1
		s.scrollback.DropFront()
	}
	if s.scrollback.Len() == 0 {
		s.sbBytes = 0
	}
}

func (s *Screen) setMargins(top, bottom int) bool {
	if top < 0 {
		top = 0
	}
	if bottom >= s.rows {
		bottom = s.rows - 1
	}
	if top >= bottom {
		return false
	}
	s.top, s.bottom = top, bottom
	s.cursor.X = 0
	if s.cursor.Y < top || s.cursor.Y > bottom {
		s.cursor.Y = top
	}
	s.cursor.PendingWrap = false
	return true
}

func (s *Screen) setLeftRightMargins(left, right int) bool {
	if left < 0 {
		left = 0
	}
	if right >= s.cols {
		right = s.cols - 1
	}
	if left >= right {
		return false
	}
	s.left, s.right = left, right
	s.cursor.X = left
	s.cursor.PendingWrap = false
	return true
}

func (s *Screen) saveCursor(origin bool) {
	s.saved = savedCursor{
		X:           s.cursor.X,
		Y:           s.cursor.Y,
		Style:       s.pen,
		Charsets:    s.charsets,
		GL:          s.gl,
		Origin:      origin,
		PendingWrap: s.cursor.PendingWrap,
		Protected:   s.cursor.Protected,
		Visible:     s.cursor.Visible,
		Valid:       true,
	}
}

func (s *Screen) restoreCursor() (origin bool, ok bool) {
	if !s.saved.Valid {
		return false, false
	}
	sv := s.saved
	s.cursor.X, s.cursor.Y = sv.X, sv.Y
	s.cursor.PendingWrap = sv.PendingWrap
	s.cursor.Protected = sv.Protected
	s.cursor.Visible = sv.Visible
	s.pen = sv.Style
	s.charsets = sv.Charsets
	s.gl = sv.GL
	s.clampCursor()
	return sv.Origin, true
}

func (s *Screen) setCharset(slot int, cs Charset) {
	if slot >= 0 && slot < 4 {
		s.charsets[slot] = cs
	}
}

func (s *Screen) singleShift(slot int) { s.ss = slot }

func (s *Screen) selectGL(slot int) {
	if slot >= 0 && slot < 4 {
		s.gl = slot
	}
}

// resize changes the grid size without reflowing text. When shrinking rows,
// rows are dropped from the top as needed to keep the cursor visible; those
// rows are pushed to scrollback when possible.
func (s *Screen) resize(cols, rows int) {
	oldCols := s.cols
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	if cols == s.cols && rows == s.rows {
		return
	}
	if s.reflow && cols != s.cols {
		s.resizeReflowPending(cols, rows)
		return
	}
	s.resizePlain(cols, rows, oldCols)
}

func (s *Screen) resizeReflowPending(cols, rows int) {
	pending := s.cursor.PendingWrap
	s.resizeReflow(cols, rows)
	if pending && s.cursor.X+1 < s.cols {
		s.cursor.X++
		s.cursor.PendingWrap = false
	}
	s.fixWideEdges()
	s.fixSpacerHeads()
}

func (s *Screen) resizePlain(cols, rows, oldCols int) {
	pull := s.resizePullRows(rows)
	dropTop, dropBottom := s.resizeDrops(rows)
	for i := 0; i < dropTop; i++ {
		if s.maxScrollback > 0 {
			s.pushScrollback(resizeRow(s.lines[i], cols))
		}
	}
	keep := len(s.lines) - dropTop - dropBottom
	if keep > rows-pull {
		keep = rows - pull
	}
	newLines := make([]Row, rows)
	if pull > 0 {
		start := s.scrollback.Len() - pull
		var pullScratch []Cell
		for i := 0; i < pull; i++ {
			var row Row
			if cols != oldCols {
				row = decodeHistoryRowInto(&s.scrollback.log, start+i, pullScratch)
				pullScratch = row.Cells
			} else {
				row = s.scrollback.At(start + i)
			}
			newLines[i] = resizeRow(row, cols)
		}
		s.scrollback.Truncate(start, nil)
	}
	for i := 0; i < keep; i++ {
		newLines[pull+i] = resizeRow(s.lines[dropTop+i], cols)
	}
	for i := pull + keep; i < rows; i++ {
		newLines[i] = blankRowOf(cols, s.eraseStyle())
	}
	s.spare = nil
	s.lines = newLines
	if cols != oldCols {
		s.resizeScrollbackWidth(cols)
	}

	s.cols, s.rows = cols, rows
	if s.cursor.PendingWrap && cols > oldCols {
		s.cursor.X++
		s.cursor.PendingWrap = false
	}
	s.top, s.bottom = 0, rows-1
	s.left, s.right = 0, cols-1
	s.cursor.Y += pull - dropTop
	s.clampCursor()
	s.saved.Valid = false
	s.fixWideEdges()
	s.fixSpacerHeads()
}

func (s *Screen) resizePullRows(rows int) int {
	if rows > s.rows && s.cursor.Y == s.rows-1 && s.maxScrollback > 0 {
		pull := rows - s.rows
		if pull > s.scrollback.Len() {
			pull = s.scrollback.Len()
		}
		return pull
	}
	return 0
}

func (s *Screen) resizeDrops(rows int) (dropTop, dropBottom int) {
	dropTop = s.rows - rows
	if dropTop < 0 {
		dropTop = 0
	}
	if dropTop > len(s.lines) {
		dropTop = len(s.lines)
	}
	for dropBottom < dropTop && len(s.lines)-dropBottom-1 > s.cursor.Y && rowBlank(s.lines[len(s.lines)-1-dropBottom]) {
		dropBottom++
	}
	dropTop -= dropBottom
	return dropTop, dropBottom
}

func (s *Screen) resizeScrollbackWidth(cols int) {
	var scratch []Cell
	for i := 0; i < s.scrollback.Len(); i++ {
		row := decodeHistoryRowInto(&s.scrollback.log, i, scratch)
		scratch = row.Cells
		s.scrollback.Set(i, resizeRow(row, cols))
	}
	s.rebuildScrollbackBytes()
}
func (s *Screen) markDirty(y int) {
	if y >= 0 && y < len(s.lines) {
		s.lines[y].Dirty = true
		s.lines[y].Gen = s.nextGen()
	}
}

// ClearDirty resets all dirty row flags.
func (t *Terminal) lockedClearDirty() {
	for i := range t.screen.lines {
		t.screen.lines[i].Dirty = false
	}
}

// IsDirty reports whether a screen row changed since ClearDirty.
func (t *Terminal) lockedIsDirty(y int) bool {
	return y >= 0 && y < len(t.screen.lines) && t.screen.lines[y].Dirty
}

func (s *Screen) blankAfterErase(y int, style Style, force bool) {
	if force || s.protectedMode != ProtectedISO {
		s.lines[y].Blank = style == (Style{})
		return
	}
	s.syncBlank(y)
}

func (s *Screen) syncBlank(y int) {
	if y >= 0 && y < len(s.lines) {
		s.lines[y].Blank = rowBlank(s.lines[y])
	}
}

func rowBlank(r Row) bool {
	// Combining pointers are deliberately ignored, matching the field checks
	// this replaced. The other fields occupy words 1-4; word 4's high half is
	// Cell padding.
	for i := range r.Cells {
		w := (*[5]uint64)(unsafe.Pointer(&r.Cells[i]))
		if w[1]|w[2]|w[3]|(w[4]&0xffffffff) != 0 {
			return false
		}
	}
	return true
}

func (s *Screen) fixSpacerHeads() {
	for y := 0; y+1 < len(s.lines); y++ {
		if !s.lines[y].Wrapped {
			continue
		}
		next := &s.lines[y+1]
		if len(next.Cells) == 0 || !next.Cells[0].Wide {
			continue
		}
		row := &s.lines[y]
		if len(row.Cells) == 0 {
			continue
		}
		last := len(row.Cells) - 1
		if !row.Cells[last].Cont && !row.Cells[last].Wide {
			row.Cells[last] = Cell{Style: next.Cells[0].Style, Cont: true}
			row.HasWide = true
			s.syncBlank(y)
		}
	}
}

func (s *Screen) fixWideEdges() {
	for y := range s.lines {
		row := &s.lines[y]
		for x := 0; x < len(row.Cells); x++ {
			if row.Cells[x].Wide && (x+1 >= len(row.Cells) || !row.Cells[x+1].Cont) {
				row.Cells[x] = Cell{Style: row.Cells[x].Style}
			}
		}
		s.syncBlank(y)
	}
}

func resizeRow(r Row, cols int) Row {
	if len(r.Cells) == cols {
		return r
	}
	cells := make([]Cell, cols)
	n := len(r.Cells)
	if n > cols {
		n = cols
	}
	copy(cells, r.Cells[:n])
	// A wide character cut in half must not leave a continuation cell.
	if n == cols && n > 0 && cells[n-1].Wide {
		cells[n-1] = Cell{Style: cells[n-1].Style}
	}
	return Row{Cells: cells, Wrapped: r.Wrapped, ID: r.ID, Gen: newRowGen(), Blank: rowBlank(Row{Cells: cells}), HasWide: r.HasWide}
}

func blankRowOf(cols int, style Style) Row {
	cells := make([]Cell, cols)
	fillCellStyle(cells, style)
	return Row{Cells: cells, ID: newRowID(), Gen: newRowGen(), Blank: true}
}
