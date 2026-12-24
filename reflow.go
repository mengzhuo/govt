package govt

// reflowLine is one logical line (a run of wrapped rows) during resize.
type reflowLine struct {
	cells     []Cell
	id        uint64
	cursorOff int
	topOff    int
	prompt    SemanticPromptKind
	hasCursor bool
	hasTop    bool
}

type reflowPos struct {
	row, col int
	ok       bool
}

func blankCell(c Cell) bool {
	return c.Rune == 0 && !c.Cont && c.Combining.Len() == 0
}

// resizeReflow re-wraps the whole primary history at the new width. The
// viewport keeps the row that was at its top; the cursor stays visible.
func (s *Screen) resizeReflow(cols, rows int) {
	if !s.reflowHasText() && s.scrollback.Len() == 0 {
		s.resizeReflowBlank(cols, rows)
		return
	}
	rowsAll, cursorPos, topPos := s.reflowScreenRows(cols)
	if len(rowsAll) == 0 {
		rowsAll = []Row{blankRowOf(cols, s.eraseStyle())}
	}
	start := reflowScrollStart(len(rowsAll), rows, topPos, cursorPos)
	s.setReflowRows(rowsAll, start, rows, cols)
	s.setReflowCursor(cursorPos, start, rows)
}

func (s *Screen) reflowHasText() bool {
	for _, r := range s.lines {
		for _, c := range r.Cells {
			if !c.IsBlank() && c.Rune != ' ' {
				return true
			}
		}
	}
	return false
}

func (s *Screen) resizeReflowBlank(cols, rows int) {
	s.lines = make([]Row, rows)
	for i := range s.lines {
		s.lines[i] = blankRowOf(cols, s.eraseStyle())
	}
	s.scrollback.Clear()
	s.sbBytes = 0
	s.spare = nil
	s.cols, s.rows = cols, rows
	s.top, s.bottom = 0, rows-1
	s.left, s.right = 0, cols-1
	if s.cursor.Y >= rows {
		s.cursor.Y = rows - 1
	}
	if s.cursor.X >= cols {
		s.cursor.X = cols - 1
	}
	s.cursor.PendingWrap = false
}

// reflowScreenRows streams history rows through one reusable decode scratch
// and one reusable logical-line cell buffer. This avoids decoding the whole
// scrollback into a temporary []Row before reflow.
func (s *Screen) reflowScreenRows(cols int) ([]Row, reflowPos, reflowPos) {
	sbLen := s.scrollback.Len()
	total := sbLen + len(s.lines)
	rowsAll := make([]Row, 0, total)
	lineCells := make([]Cell, 0, s.cols*2)
	cur := reflowLine{cells: lineCells, cursorOff: -1, topOff: -1}
	var cursorPos, topPos reflowPos
	finish := func() {
		trim := reflowLineTrim(cur.cells, cur)
		rr, cp, tp := rewrapLogicalLine(cur.cells[:trim], cols, cur.hasCursor, cur.cursorOff, cur.hasTop, cur.topOff, cur.id)
		if len(rr) > 0 {
			rr[0].Prompt = cur.prompt
		}
		base := len(rowsAll)
		if cp.ok {
			cp.row += base
			cursorPos = cp
		}
		if tp.ok {
			tp.row += base
			topPos = tp
		}
		rowsAll = append(rowsAll, rr...)
		lineCells = cur.cells[:0]
		cur = reflowLine{cells: lineCells, cursorOff: -1, topOff: -1}
	}
	cursorAbs := sbLen + s.cursor.Y
	var scratch []Cell
	for i := 0; i < total; i++ {
		var r Row
		if i < sbLen {
			r = decodeHistoryRowInto(&s.scrollback.log, i, scratch)
			scratch = r.Cells
		} else {
			r = s.lines[i-sbLen]
		}
		if cur.id == 0 {
			cur.id = r.ID
			cur.prompt = r.Prompt
		}
		if i == cursorAbs {
			cur.hasCursor = true
			cur.cursorOff = len(cur.cells) + s.cursor.X
		}
		if i == sbLen {
			cur.hasTop = true
			cur.topOff = len(cur.cells)
		}
		cur.cells = append(cur.cells, r.Cells...)
		if !r.Wrapped {
			finish()
		}
	}
	if len(cur.cells) > 0 || cur.hasCursor || cur.hasTop {
		finish()
	}
	return rowsAll, cursorPos, topPos
}

func reflowLineTrim(cells []Cell, ln reflowLine) int {
	trim := len(cells)
	for trim > 0 && blankCell(cells[trim-1]) {
		trim--
	}
	need := 0
	if ln.hasCursor && ln.cursorOff+1 > need {
		need = ln.cursorOff + 1
	}
	if ln.hasTop && ln.topOff+1 > need {
		need = ln.topOff + 1
	}
	if need > trim {
		trim = need
	}
	if trim > len(cells) {
		trim = len(cells)
	}
	return trim
}

func reflowScrollStart(rowCount, rows int, topPos, cursorPos reflowPos) int {
	maxStart := rowCount - rows
	if maxStart < 0 {
		maxStart = 0
	}
	start := maxStart
	if topPos.ok {
		start = topPos.row
	}
	if start > maxStart {
		start = maxStart
	}
	if cursorPos.ok {
		if cursorPos.row < start {
			start = cursorPos.row
		}
		if cursorPos.row >= start+rows {
			start = cursorPos.row - rows + 1
		}
	}
	if start > maxStart {
		start = maxStart
	}
	if start < 0 {
		start = 0
	}
	return start
}

func (s *Screen) setReflowRows(rowsAll []Row, start, rows, cols int) {
	sb := rowsAll[:start]
	if len(sb) > s.maxScrollback {
		sb = sb[len(sb)-s.maxScrollback:]
	}
	s.scrollback.SetRows(sb, s.maxScrollback)
	s.rebuildScrollbackBytes()

	newLines := s.lines[:0]
	if cap(newLines) < rows {
		newLines = make([]Row, rows)
	} else {
		newLines = newLines[:rows]
	}
	for i := range newLines {
		newLines[i] = blankRowOf(cols, s.eraseStyle())
	}
	copy(newLines, rowsAll[start:min(start+rows, len(rowsAll))])
	s.lines = newLines
	s.cols, s.rows = cols, rows
	s.top, s.bottom = 0, rows-1
	s.left, s.right = 0, cols-1
	s.saved.Valid = false
}

func (s *Screen) setReflowCursor(cursorPos reflowPos, start, rows int) {
	if cursorPos.ok {
		s.cursor.Y = cursorPos.row - start
		s.cursor.X = cursorPos.col
	} else {
		s.cursor.Y = rows - 1
		s.cursor.X = 0
	}
	s.cursor.PendingWrap = false
	s.clampCursor()
}

// rewrapLogicalLine re-wraps one logical line at cols and maps the cursor and
// top offsets into the new rows.
func rewrapLogicalLine(cells []Cell, cols int, hasCursor bool, cursorOff int, hasTop bool, topOff int, id uint64) ([]Row, reflowPos, reflowPos) {
	var (
		rows []Row
		row  = blankRowOf(cols, Style{})
		col  int
		cp   reflowPos
		tp   reflowPos
	)

	for idx := 0; idx < len(cells); idx++ {
		c := cells[idx]
		if c.Cont {
			setReflowPos(&cp, hasCursor, idx, cursorOff, len(rows), max(col-1, 0))
			setReflowPos(&tp, hasTop, idx, topOff, len(rows), max(col-1, 0))
			continue
		}

		w := 1
		if c.Wide {
			w = 2
		}
		if w == 2 && col == cols-1 {
			rows = append(rows, row)
			row = blankRowOf(cols, Style{})
			col = 0
		}
		setReflowPos(&cp, hasCursor, idx, cursorOff, len(rows), col)
		setReflowPos(&tp, hasTop, idx, topOff, len(rows), col)

		row.Cells[col] = c
		if w == 2 && col+1 < cols {
			row.Cells[col+1] = Cell{Style: c.Style, Link: c.Link, Cont: true}
			row.HasWide = true
		}
		col += w
		if col >= cols {
			rows = append(rows, row)
			row = blankRowOf(cols, Style{})
			col = 0
		}
	}

	if hasCursor && !cp.ok {
		cp = endReflowPos(rows, col, cols)
	}
	if hasTop && !tp.ok {
		tp = endReflowPos(rows, col, cols)
	}
	if col > 0 || len(rows) == 0 {
		rows = append(rows, row)
	}
	for i := 0; i < len(rows)-1; i++ {
		rows[i].Wrapped = true
	}
	lineID := id
	if lineID == 0 {
		lineID = newRowID()
	}
	for i := range rows {
		rows[i].ID = lineID
	}
	return rows, cp, tp
}

func setReflowPos(dst *reflowPos, enabled bool, idx, target, row, col int) {
	if enabled && idx == target {
		*dst = reflowPos{row: row, col: col, ok: true}
	}
}

func endReflowPos(rows []Row, col, cols int) reflowPos {
	if len(rows) == 0 {
		return reflowPos{row: 0, col: min(col, cols-1), ok: true}
	}
	if col > 0 {
		return reflowPos{row: len(rows), col: min(col, cols-1), ok: true}
	}
	return reflowPos{row: len(rows) - 1, col: cols - 1, ok: true}
}
