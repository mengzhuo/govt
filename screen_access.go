package govt

// Row returns the active screen row y. The returned row aliases terminal
// storage; callers must not retain it across writes and must not use it
// concurrently with terminal or screen mutations. It is not guarded after
// this call returns.
func (s *Screen) lockedRow(y int) *Row {
	if y < 0 || y >= s.rows {
		return nil
	}
	return &s.lines[y]
}

// SaveCursor saves the cursor state (DECSC).
func (s *Screen) lockedSaveCursor() { s.saveCursor(false) }

// SaveCursorOrigin saves the cursor and whether it is confined to the scroll region.
func (s *Screen) lockedSaveCursorOrigin(origin bool) { s.saveCursor(origin) }

// RestoreCursor restores the cursor state (DECRC).
func (s *Screen) lockedRestoreCursor() { s.restoreCursor() }

// DeleteLines deletes n lines at the cursor.
func (s *Screen) lockedDeleteLines(n int) { s.deleteLines(n) }

// SetCursor moves the cursor to x, y.
func (s *Screen) lockedSetCursor(x, y int) { s.setCursor(x, y) }

// SetMargins sets the top and bottom scrolling margins.
func (s *Screen) lockedSetMargins(top, bottom int) { s.setMargins(top, bottom) }

// SetScrollMargins sets the left and right scrolling margins (DECLRMM)
// without moving the cursor.
func (s *Screen) lockedSetScrollMargins(left, right int) {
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
func (s *Screen) lockedInsertChars(n int) { s.insertChars(n) }

// DeleteChars deletes n cells at the cursor.
func (s *Screen) lockedDeleteChars(n int) { s.deleteChars(n) }

// EraseStyle returns the current erase style.
func (s *Screen) lockedEraseStyle() Style { return s.eraseStyle() }

// InsertLines inserts n blank lines at the cursor.
func (s *Screen) lockedInsertLines(n int) { s.insertLines(n) }

// SetCursorProtected sets DECSCA protection for subsequently printed cells.
func (s *Screen) lockedSetCursorProtected(v bool) { s.cursor.Protected = v }

// SetCursorPendingWrap sets the deferred-wrap cursor state.
func (s *Screen) lockedSetCursorPendingWrap(v bool) { s.cursor.PendingWrap = v }
