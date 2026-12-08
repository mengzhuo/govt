package govt

// reflowLine is one logical line (a run of wrapped rows) during resize.
type reflowLine struct {
	id        uint64
	cells     []Cell
	prompt    SemanticPromptKind
	hasCursor bool
	cursorOff int
	hasTop    bool
	topOff    int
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
	hasText := false
	for _, r := range s.lines {
		for _, c := range r.Cells {
			if !c.IsBlank() && c.Rune != ' ' {
				hasText = true
				break
			}
		}
		if hasText {
			break
		}
	}
	if !hasText && s.scrollback.Len() == 0 {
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
		return
	}

	all := make([]Row, 0, s.scrollback.Len()+len(s.lines))
	for i := 0; i < s.scrollback.Len(); i++ {
		all = append(all, s.scrollback.At(i))
	}
	all = append(all, s.lines...)

	cursorAbs := s.scrollback.Len() + s.cursor.Y
	topAbs := s.scrollback.Len()

	var lines []reflowLine
	cur := newReflowLine()
	for i, r := range all {
		if cur.id == 0 {
			cur.id = r.ID
			cur.prompt = r.Prompt
		}
		if i == cursorAbs {
			cur.hasCursor = true
			cur.cursorOff = len(cur.cells) + s.cursor.X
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

	rowsAll := make([]Row, 0, len(all))
	var (
		cursorPos reflowPos
		topPos    reflowPos
	)
	for _, ln := range lines {
		cells := ln.cells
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

		rr, cp, tp := rewrapLogicalLine(cells[:trim], cols, ln.hasCursor, ln.cursorOff, ln.hasTop, ln.topOff, ln.id)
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
	if len(rowsAll) == 0 {
		rowsAll = []Row{blankRowOf(cols, s.eraseStyle())}
	}

	maxStart := len(rowsAll) - rows
	if maxStart < 0 {
		maxStart = 0
	}
	start := 0
	if topPos.ok {
		start = topPos.row
	} else {
		start = maxStart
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
			if hasCursor && idx == cursorOff {
				cp = reflowPos{row: len(rows), col: maxInt(col-1, 0), ok: true}
			}
			if hasTop && idx == topOff {
				tp = reflowPos{row: len(rows), col: maxInt(col-1, 0), ok: true}
			}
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
		if hasCursor && idx == cursorOff {
			cp = reflowPos{row: len(rows), col: col, ok: true}
		}
		if hasTop && idx == topOff {
			tp = reflowPos{row: len(rows), col: col, ok: true}
		}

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

func endReflowPos(rows []Row, col, cols int) reflowPos {
	if len(rows) == 0 {
		return reflowPos{row: 0, col: min(col, cols-1), ok: true}
	}
	if col > 0 {
		return reflowPos{row: len(rows), col: min(col, cols-1), ok: true}
	}
	return reflowPos{row: len(rows) - 1, col: cols - 1, ok: true}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
