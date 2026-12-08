package govt

// Row returns the active screen row y. The returned row aliases terminal
// storage; callers must not retain it across writes.
func (s *Screen) Row(y int) *Row {
	if y < 0 || y >= s.rows {
		return nil
	}
	return &s.lines[y]
}

// SaveCursor saves the cursor state (DECSC).
func (s *Screen) SaveCursor() { s.saveCursor(false) }

// SaveCursorOrigin saves the cursor and whether it is confined to the scroll region.
func (s *Screen) SaveCursorOrigin(origin bool) { s.saveCursor(origin) }

// RestoreCursor restores the cursor state (DECRC).
func (s *Screen) RestoreCursor() { s.restoreCursor() }

// DeleteLines deletes n lines at the cursor.
func (s *Screen) DeleteLines(n int) { s.deleteLines(n) }

// SetCursor moves the cursor to x, y.
func (s *Screen) SetCursor(x, y int) { s.setCursor(x, y) }

// SetMargins sets the top and bottom scrolling margins.
func (s *Screen) SetMargins(top, bottom int) { s.setMargins(top, bottom) }

// SetScrollMargins sets the left and right scrolling margins (DECLRMM).
func (s *Screen) SetScrollMargins(left, right int) {
	if left < 0 {
		left = 0
	}
	if right >= s.cols {
		right = s.cols - 1
	}
	if left < right {
		s.left, s.right = left, right
	}
}

// InsertChars inserts n blank cells at the cursor.
func (s *Screen) InsertChars(n int) { s.insertChars(n) }

// DeleteChars deletes n cells at the cursor.
func (s *Screen) DeleteChars(n int) { s.deleteChars(n) }

// EraseStyle returns the current erase style.
func (s *Screen) EraseStyle() Style { return s.eraseStyle() }

// InsertLines inserts n blank lines at the cursor.
func (s *Screen) InsertLines(n int) { s.insertLines(n) }

// SetCursorProtected sets DECSCA protection for subsequently printed cells.
func (s *Screen) SetCursorProtected(v bool) { s.cursor.Protected = v }

// SetCursorPendingWrap sets the deferred-wrap cursor state.
func (s *Screen) SetCursorPendingWrap(v bool) { s.cursor.PendingWrap = v }

// Report encodes the color-scheme report for CSI ? 996 n.
func (s ColorScheme) Report() string { return encodeColorSchemeReport(s) }

// Report encodes the visibility report for CSI ? 998 n.
func (v Visibility) Report() string { return encodeVisibilityReport(v) }
