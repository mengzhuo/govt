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

func newReflowLine() reflowLine {
	return reflowLine{cursorOff: -1, topOff: -1}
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
	all := s.reflowAllRows()
	cursorAbs := s.scrollback.Len() + s.cursor.Y
	topAbs := s.scrollback.Len()
	lines := collectReflowLines(all, cursorAbs, topAbs, s.cursor.X)
	rowsAll, cursorPos, topPos := reflowLines(lines, cols)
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

func (s *Screen) reflowAllRows() []Row {
	all := make([]Row, 0, s.scrollback.Len()+len(s.lines))
	for i := 0; i < s.scrollback.Len(); i++ {
		all = append(all, s.scrollback.At(i))
	}
	return append(all, s.lines...)
}

func collectReflowLines(all []Row, cursorAbs, topAbs, cursorX int) []reflowLine {
	lines := make([]reflowLine, 0, len(all))
	cur := newReflowLine()
	for i, r := range all {
		if cur.id == 0 {
			cur.id = r.ID
			cur.prompt = r.Prompt
		}
		if i == cursorAbs {
			cur.hasCursor = true
			cur.cursorOff = len(cur.cells) + cursorX
		}
		if i == topAbs {
			cur.hasTop = true
			cur.topOff = len(cur.cells)
		}
		cur.cells = append(cur.cells, r.Cells...)
		if !r.Wrapped {
			lines = append(lines, cur)
			cur = newReflowLine()
		}
	}
	if len(cur.cells) > 0 || cur.hasCursor || cur.hasTop {
		lines = append(lines, cur)
	}
	return lines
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

func reflowLines(lines []reflowLine, cols int) ([]Row, reflowPos, reflowPos) {
	rowsAll := make([]Row, 0, len(lines))
	var (
		cursorPos reflowPos
		topPos    reflowPos
	)
	for _, ln := range lines {
		trim := reflowLineTrim(ln.cells, ln)
		rr, cp, tp := rewrapLogicalLine(ln.cells[:trim], cols, ln.hasCursor, ln.cursorOff, ln.hasTop, ln.topOff, ln.id)
		if len(rr) > 0 {
			rr[0].Prompt = ln.prompt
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
	}
	return rowsAll, cursorPos, topPos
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
