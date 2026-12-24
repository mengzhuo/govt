package govt

import "io"

// This file contains the synchronized entry points for exported Terminal and
// Screen methods. Their implementations live beside the locked* methods in
// each source file.

func (t *Terminal) CSI(p *CSIParams, intermediates []byte, final byte) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedCSI(p, intermediates, final)
}

// DCS implements Handler, starting a DCS string.
func (t *Terminal) DCS(p *CSIParams, intermediates []byte, final byte) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedDCS(p, intermediates, final)
}

// DCSData collects DCS payload bytes.
func (t *Terminal) DCSData(b byte) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedDCSData(b)
}

// DCSEnd handles a completed DCS string.
func (t *Terminal) DCSEnd() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedDCSEnd()
}

// HistoryLen returns the number of rows available to a scrollback renderer.
func (t *Terminal) HistoryLen() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedHistoryLen()
}

// HistoryCell returns a cell in history coordinates. Row 0 is the oldest
// scrollback row; HistoryLen()-1 is the bottom visible row.
func (t *Terminal) HistoryCell(row, col int) Cell {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedHistoryCell(row, col)
}

// HistoryRow returns an immutable copy of a history row.
func (t *Terminal) HistoryRow(row int) RowView {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedHistoryRow(row)
}

// HistoryRowRef returns a borrowed history row view. Scrollback rows are
// decoded into the bounded decode cache on demand; visible-screen rows alias
// the live grid. The view is valid only until the next terminal mutation (and
// must not be read concurrently with writers); callers that retain it must
// copy the cells or use HistoryRow. WithHistoryRow and HistoryRowText confine
// the borrow automatically and are preferred.
func (t *Terminal) HistoryRowRef(row int) RowView {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedHistoryRowRef(row)
}

// WithHistoryRow calls fn with a borrowed read-only view of one history row.
// The view may point at decoded scrollback cache cells or the live grid: code
// inside fn must not modify the cells, mutate the terminal, or retain the view
// after fn returns. fn runs while the terminal's read lock is held and must
// not call Terminal or Screen methods (that would deadlock). If the data must
// outlive the borrow, copy it or use HistoryRow.
func (t *Terminal) WithHistoryRow(row int, fn func(RowView)) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	t.lockedWithHistoryRow(row, fn)
}

// HistoryRowText returns the text of a history row with trailing blanks
// removed, without materialising its cells.
func (t *Terminal) HistoryRowText(row int) string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedHistoryRowText(row)
}

// AppendHistoryText appends all history rows in order to dst, separated by
// newlines, without a trailing newline. It returns the extended buffer. No
// per-row strings or dense rows are allocated; dst grows only as needed.
func (t *Terminal) AppendHistoryText(dst []byte) []byte {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedAppendHistoryText(dst)
}

// AppendHistoryText appends all history rows in order to dst, separated by
// newlines, without a trailing newline.
func (s *Screen) AppendHistoryText(dst []byte) []byte {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.appendHistoryText(dst)
}

// HistoryRowLen returns the cell count of a history row without copying it.
func (t *Terminal) HistoryRowLen(row int) int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedHistoryRowLen(row)
}

// HistoryRowWrapped reports whether a history row soft-wraps without copying it.
func (t *Terminal) HistoryRowWrapped(row int) bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedHistoryRowWrapped(row)
}

// RowID returns the logical-line ID for a history row. Wrapped rows share an
// ID, and the ID survives scrolling and reflow.
func (t *Terminal) RowID(row int) uint64 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedRowID(row)
}

// HistoryCell returns a cell in history coordinates.
func (s *Screen) HistoryCell(row, col int) Cell {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedHistoryCell(row, col)
}

// HistoryRow returns an immutable copy of a history row.
func (s *Screen) HistoryRow(row int) RowView {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedHistoryRow(row)
}

// HistoryRowRef returns a borrowed history row view. Scrollback rows are
// decoded into the bounded decode cache on demand; visible-screen rows alias
// the live grid. It is valid only until the next screen mutation and is not
// guarded after the call returns; do not use it concurrently with writers.
// Use WithHistoryRow for synchronized access or HistoryRow for a retained copy.
func (s *Screen) HistoryRowRef(row int) RowView {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedHistoryRowRef(row)
}

// WithHistoryRow calls fn with a borrowed read-only view of one history row.
// Cells may be decoded scrollback cache cells or live grid cells; the same
// lifetime rules as HistoryRowRef apply. fn runs while the read lock is held
// and must not call Terminal or Screen methods (that would deadlock).
func (s *Screen) WithHistoryRow(row int, fn func(RowView)) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.lockedWithHistoryRow(row, fn)
}

// HistoryRowText returns the text of a history row without materialising cells.
func (s *Screen) HistoryRowText(row int) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedHistoryRowText(row)
}

// RowID returns the logical-line ID for a history row.
func (s *Screen) RowID(row int) uint64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedRowID(row)
}

// HistoryRowID returns the logical-line ID for a history row.
func (s *Screen) HistoryRowID(row int) uint64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedHistoryRowID(row)
}

// DefaultCursorStyle returns the style used by reset.
func (t *Terminal) DefaultCursorStyle() (CursorStyle, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedDefaultCursorStyle()
}

// SetDefaultCursor configures the cursor shape used by a full reset and
// applies it to the active cursor immediately.
func (t *Terminal) SetDefaultCursor(style CursorStyle, blink bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedSetDefaultCursor(style, blink)
}

// Viewport returns the current scroll position.
func (t *Terminal) Viewport() Viewport {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedViewport()
}

// ScrollBy scrolls the viewport by rows. Positive values move toward older
// history; negative values move toward the bottom.
func (t *Terminal) ScrollBy(rows int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedScrollBy(rows)
}

// ScrollToRow scrolls so history row is the top visible row, when possible.
func (t *Terminal) ScrollToRow(row int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedScrollToRow(row)
}

// ScrollToBottom returns the viewport to the live screen.
func (t *Terminal) ScrollToBottom() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedScrollToBottom()
}

// AtBottom reports whether the viewport is at the live bottom.
func (t *Terminal) AtBottom() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedAtBottom()
}

// TopHistoryRow returns the history index of the first visible row.
func (t *Terminal) TopHistoryRow() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedTopHistoryRow()
}

// OSC dispatches an OSC payload.
func (t *Terminal) OSC(data []byte) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedOSC(data)
}

// HyperlinkURI returns the URI for a cell hyperlink id.
func (t *Terminal) HyperlinkURI(id uint32) string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedHyperlinkURI(id)
}

// Hyperlinks returns the immutable id-to-URI table used by cells. The table
// is shared by render frames and must not be modified; copy it first if a
// mutable view is needed. It returns nil when there are no links.
func (t *Terminal) Hyperlinks() map[uint32]string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedHyperlinks()
}

// ActiveHyperlink returns the active OSC 8 hyperlink id and URI.
func (t *Terminal) ActiveHyperlink() (uint32, string) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedActiveHyperlink()
}

// Pages splits the screen history into fixed-capacity pages.
func (s *Screen) Pages() PageList {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedPages()
}

// PinAt returns a pin for a history cell.
func (s *Screen) PinAt(row, col int) Pin {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedPinAt(row, col)
}

// Valid reports whether the pin still refers to the same screen generation.
func (s *Screen) Valid(p Pin) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedValid(p)
}

// PaletteColor returns palette entry i.
func (t *Terminal) PaletteColor(i int) Color {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedPaletteColor(i)
}

// PaletteRef returns the immutable active palette. Callers must not mutate it.
func (t *Terminal) PaletteRef() *Palette {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedPaletteRef()
}

// SetPaletteColor replaces palette entry i.
func (t *Terminal) SetPaletteColor(i int, c Color) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedSetPaletteColor(i, c)
}

// DefaultForeground returns the default foreground color.
func (t *Terminal) DefaultForeground() Color {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedDefaultForeground()
}

// DefaultBackground returns the default background color.
func (t *Terminal) DefaultBackground() Color {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedDefaultBackground()
}

// CursorColor returns the current cursor color.
func (t *Terminal) CursorColor() Color {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedCursorColor()
}

// PaletteSnapshot returns a copy of the active 256-color palette.
func (t *Terminal) PaletteSnapshot() Palette {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedPaletteSnapshot()
}

// ResolveColor turns a Color into an RGB triple, resolving palette entries and
// the default foreground.
func (t *Terminal) ResolveColor(c Color) (r, g, b uint8) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedResolveColor(c)
}

// Cols returns the screen width in cells.
func (s *Screen) Cols() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedCols()
}

// Rows returns the screen height in cells.
func (s *Screen) Rows() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedRows()
}

// Cursor returns a copy of the cursor state.
func (s *Screen) Cursor() Cursor {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedCursor()
}

// Pen returns the currently active drawing style.
func (s *Screen) Pen() Style {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedPen()
}

// SetStyleAllocFailure installs a test hook that simulates style allocation
// failure. It returns true when the current SGR update should be rolled back.
func (s *Screen) SetStyleAllocFailure(f func() bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedSetStyleAllocFailure(f)
}

// Margins returns the scrolling margins (inclusive, zero-based).
func (s *Screen) Margins() (top, bottom, left, right int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedMargins()
}

// Cell returns the cell at (x, y). Out-of-range coordinates return an empty
// cell.
func (s *Screen) Cell(x, y int) Cell {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedCell(x, y)
}

// Line returns the text of visible row y with trailing blanks removed.
func (s *Screen) Line(y int) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedLine(y)
}

// RowWrapped reports whether visible row y is wrapped onto the next row.
func (s *Screen) RowWrapped(y int) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedRowWrapped(y)
}

// ScrollbackLen returns the number of rows above the visible screen.
func (s *Screen) ScrollbackLen() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedScrollbackLen()
}

// ScrollbackLine returns the text of scrollback row i, where 0 is the oldest
// retained row.
func (s *Screen) ScrollbackLine(i int) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedScrollbackLine(i)
}

// ScrollbackCell returns a cell from scrollback.
func (s *Screen) ScrollbackCell(i, x int) Cell {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedScrollbackCell(i, x)
}

// HistoryLen returns the number of rows available to a scrollback renderer.
func (s *Screen) HistoryLen() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedHistoryLen()
}

// HistoryLine returns row i in history coordinates, where 0 is the oldest
// scrollback row and HistoryLen()-1 is the bottom visible row.
func (s *Screen) HistoryLine(i int) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedHistoryLine(i)
}

// EraseLine erases a line, optionally respecting protected cells in DEC mode.
func (s *Screen) EraseLine(mode int, style Style, force bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedEraseLine(mode, style, force)
}

// EraseDisplay erases the display, optionally respecting protected cells in DEC mode.
func (s *Screen) EraseDisplay(mode int, style Style, force bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedEraseDisplay(mode, style, force)
}

// EraseChars erases n characters, optionally respecting protected cells.
func (s *Screen) EraseChars(n int, force bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedEraseChars(n, force)
}

// ClearRows blanks active rows top through bottom without removing them.
func (s *Screen) ClearRows(top, bottom int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedClearRows(top, bottom)
}

// EraseActive removes active rows 0 through y, shifting the remaining rows
// up and leaving blank rows at the bottom.
func (s *Screen) EraseActive(y int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedEraseActive(y)
}

// ScrollClear moves all non-blank active rows into scrollback, clears the
// active screen, and returns the cursor to the top-left.
func (s *Screen) ScrollClear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedScrollClear()
}

// BackIndex moves the cursor left. At the left margin it shifts the
// scrolling region's columns right, inserting a blank column.
func (s *Screen) BackIndex() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedBackIndex()
}

// ForwardIndex moves the cursor right. At the right margin it shifts the
// scrolling region's columns left, deleting the leftmost column.
func (s *Screen) ForwardIndex() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedForwardIndex()
}

// InsertColumns inserts n blank columns at the cursor within the
// left/right margins for every row in the scrolling region.
func (s *Screen) InsertColumns(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedInsertColumns(n)
}

// DeleteColumns deletes n columns at the cursor across the scrolling region.
func (s *Screen) DeleteColumns(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedDeleteColumns(n)
}

// CursorScrollRegionUp scrolls rows top..bottom up one row, leaving the
// cursor in place on the new blank bottom row. Rows below bottom are
// unchanged and nothing enters scrollback.
func (s *Screen) CursorScrollRegionUp(bottom int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedCursorScrollRegionUp(bottom)
}

// CursorScrollAbove scrolls the active area at and above the cursor by one
// row, leaving rows below the cursor in place.
func (s *Screen) CursorScrollAbove() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedCursorScrollAbove()
}

// ClearDirty resets all dirty row flags.
func (t *Terminal) ClearDirty() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedClearDirty()
}

// IsDirty reports whether a screen row changed since ClearDirty.
func (t *Terminal) IsDirty(y int) bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedIsDirty(y)
}

// Row returns the active screen row y. The returned row aliases terminal
// storage; callers must not retain it across writes and must not use it
// concurrently with terminal or screen mutations. It is not guarded after
// this call returns.
func (s *Screen) Row(y int) *Row {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedRow(y)
}

// SaveCursor saves the cursor state (DECSC).
func (s *Screen) SaveCursor() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedSaveCursor()
}

// SaveCursorOrigin saves the cursor and whether it is confined to the scroll region.
func (s *Screen) SaveCursorOrigin(origin bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedSaveCursorOrigin(origin)
}

// RestoreCursor restores the cursor state (DECRC).
func (s *Screen) RestoreCursor() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedRestoreCursor()
}

// DeleteLines deletes n lines at the cursor.
func (s *Screen) DeleteLines(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedDeleteLines(n)
}

// SetCursor moves the cursor to x, y.
func (s *Screen) SetCursor(x, y int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedSetCursor(x, y)
}

// SetMargins sets the top and bottom scrolling margins.
func (s *Screen) SetMargins(top, bottom int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedSetMargins(top, bottom)
}

// SetScrollMargins sets the left and right scrolling margins (DECLRMM)
// without moving the cursor.
func (s *Screen) SetScrollMargins(left, right int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedSetScrollMargins(left, right)
}

// InsertChars inserts n blank cells at the cursor.
func (s *Screen) InsertChars(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedInsertChars(n)
}

// DeleteChars deletes n cells at the cursor.
func (s *Screen) DeleteChars(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedDeleteChars(n)
}

// EraseStyle returns the current erase style.
func (s *Screen) EraseStyle() Style {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lockedEraseStyle()
}

// InsertLines inserts n blank lines at the cursor.
func (s *Screen) InsertLines(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedInsertLines(n)
}

// SetCursorProtected sets DECSCA protection for subsequently printed cells.
func (s *Screen) SetCursorProtected(v bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedSetCursorProtected(v)
}

// SetCursorPendingWrap sets the deferred-wrap cursor state.
func (s *Screen) SetCursorPendingWrap(v bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockedSetCursorPendingWrap(v)
}

// SemanticPrompt applies an OSC 133-style semantic prompt transition.
func (t *Terminal) SemanticPrompt(action SemanticAction) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedSemanticPrompt(action)
}

// SemanticPromptOptions applies a semantic prompt transition with OSC 133
// click options such as cl=line and click_events=1.
func (t *Terminal) SemanticPromptOptions(action SemanticAction, options string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedSemanticPromptOptions(action, options)
}

// SemanticClickMode returns the current OSC 133 click mode.
func (t *Terminal) SemanticClickMode() SemanticClickMode {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedSemanticClickMode()
}

// SetPromptClickEnabled toggles semantic prompt click-to-move.
func (t *Terminal) SetPromptClickEnabled(v bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedSetPromptClickEnabled(v)
}

// SetProtectedMode sets the DECSCA protection mode and cursor state.
func (t *Terminal) SetProtectedMode(m ProtectedMode) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedSetProtectedMode(m)
}

// PromptClickMove returns how many input cells to move left or right to reach
// a click at (x,y). It only acts when the cursor is in input mode.
func (t *Terminal) PromptClickMove(x, y int) PromptMove {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedPromptClickMove(x, y)
}

// CursorIsAtPrompt reports whether the cursor row is a semantic prompt.
func (t *Terminal) CursorIsAtPrompt() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedCursorIsAtPrompt()
}

// Semantic returns the cursor's current semantic content.
func (t *Terminal) Semantic() SemanticContent {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedSemantic()
}

// RowPrompt returns the row's semantic prompt kind.
func (t *Terminal) RowPrompt(row int) SemanticPromptKind {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedRowPrompt(row)
}

// CloneRows returns a terminal containing a copy of rows top through bottom.
// The rows are copied, not shared, and the source terminal is unchanged.
func (t *Terminal) CloneRows(top, bottom int) *Terminal {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedCloneRows(top, bottom)
}

// DECCOLM switches between 80 and 132 columns when DEC mode 40 is enabled.
func (t *Terminal) DECCOLM(cols int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedDECCOLM(cols)
}

// ClearHistory drops primary scrollback without changing active rows. The
// ring buffer and cell slices are kept for reuse; use ReleaseScrollback to
// return the memory.
func (t *Terminal) ClearHistory() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedClearHistory()
}

// ReleaseScrollback drops primary scrollback and its reusable storage.
func (t *Terminal) ReleaseScrollback() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedReleaseScrollback()
}

// ScrollbackBytes returns the current scrollback size in logical text bytes,
// including one newline per row. It is computed on demand and allocation-free.
func (t *Terminal) ScrollbackBytes() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedScrollbackBytes()
}

// SetScrollbackMaxBytes changes the primary scrollback byte budget and trims
// existing history until it fits.
func (t *Terminal) SetScrollbackMaxBytes(n int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedSetScrollbackMaxBytes(n)
}

// SetScrollbackMaxRows changes the row cap of the primary scrollback and
// trims existing history to fit.
func (t *Terminal) SetScrollbackMaxRows(n int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedSetScrollbackMaxRows(n)
}

// Write feeds terminal output into the emulator.
func (t *Terminal) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.lockedWrite(p)
}

// WriteString feeds a string into the emulator.
func (t *Terminal) WriteString(s string) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.lockedWriteString(s)
}

// Size returns the screen size in cells.
func (t *Terminal) Size() (cols, rows int) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedSize()
}

// Revision returns a counter that changes whenever terminal output or visible
// configuration changes. Snapshots can use it to detect stale state.
func (t *Terminal) Revision() uint64 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedRevision()
}

// ModeState returns the current input-relevant modes.
func (t *Terminal) ModeState() ModeState {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedModeState()
}

// ColorScheme returns the reported color scheme.
func (t *Terminal) ColorScheme() ColorScheme {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedColorScheme()
}

// SetColorScheme changes the reported color scheme.
func (t *Terminal) SetColorScheme(s ColorScheme) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedSetColorScheme(s)
}

// Visible reports whether the terminal is potentially visible.
func (t *Terminal) Visible() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedVisible()
}

// SetVisible changes the reported visibility state.
func (t *Terminal) SetVisible(v bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedSetVisible(v)
}

// KittyKeyboard returns the active Kitty keyboard protocol flags.
func (t *Terminal) KittyKeyboard() uint8 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedKittyKeyboard()
}

// ModifyOtherKeys returns the active xterm modifyOtherKeys level (0-2).
func (t *Terminal) ModifyOtherKeys() uint8 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedModifyOtherKeys()
}

// Screen returns the active screen.
func (t *Terminal) Screen() *Screen {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedScreen()
}

// Cell returns the visible cell at (x, y).
func (t *Terminal) Cell(x, y int) Cell {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedCell(x, y)
}

// ScrollbackLen returns the number of retained rows above the viewport.
func (t *Terminal) ScrollbackLen() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedScrollbackLen()
}

// SetPalette replaces the 256-color palette.
func (t *Terminal) SetPalette(p Palette) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedSetPalette(p)
}

// SetDefaultColors sets the default foreground, background and cursor colors.
func (t *Terminal) SetDefaultColors(fg, bg, cursor Color) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedSetDefaultColors(fg, bg, cursor)
}

// SetTitle sets the window title programmatically (the host may also receive
// OSC-driven titles through Callbacks.Title).
func (t *Terminal) SetTitle(s string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedSetTitle(s)
}

// Cursor returns the active cursor state.
func (t *Terminal) Cursor() Cursor {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedCursor()
}

// UsingAltScreen reports whether the alternate screen is active.
func (t *Terminal) UsingAltScreen() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedUsingAltScreen()
}

// Title returns the current window title.
func (t *Terminal) Title() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedTitle()
}

// IconTitle returns the current icon title.
func (t *Terminal) IconTitle() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedIconTitle()
}

// Pwd returns the working directory reported by OSC 7, if any.
func (t *Terminal) Pwd() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedPwd()
}

// PromptMark returns the last OSC 133 prompt mark (A, B, C or D), or zero.
func (t *Terminal) PromptMark() byte {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedPromptMark()
}

// PlainText returns the visible screen as plain text without trailing blanks.
func (t *Terminal) PlainText() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedPlainText()
}

// TakeResponses returns and clears buffered terminal responses. Responses are
// only buffered when no ResponseWriter was configured.
func (t *Terminal) TakeResponses() []byte {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.lockedTakeResponses()
}

// SetResponseWriter changes where terminal responses are written.
func (t *Terminal) SetResponseWriter(w io.Writer) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedSetResponseWriter(w)
}

// SetCallbacks replaces the callback set.
func (t *Terminal) SetCallbacks(cb Callbacks) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedSetCallbacks(cb)
}

// Resize changes the terminal size. The primary screen reflows wrapped text
// when the column count changes unless Options.DisableReflow was set; the
// alternate screen is only resized.
func (t *Terminal) Resize(cols, rows int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedResize(cols, rows)
}

// ResizeExact validates dimensions before mutating terminal state.
func (t *Terminal) ResizeExact(cols, rows int) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.lockedResizeExact(cols, rows)
}

// Reset performs a full terminal reset (RIS), preserving the size, palette
// and callbacks.
func (t *Terminal) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedReset()
}

// DECMode reports whether DEC private mode mode is set.
func (t *Terminal) DECMode(mode int) bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedDECMode(mode)
}

// ANSIMode reports whether ANSI mode mode is set.
func (t *Terminal) ANSIMode(mode int) bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedANSIMode(mode)
}

// Autowrap reports whether DECAWM is set.
func (t *Terminal) Autowrap() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedAutowrap()
}

// OriginMode reports whether DECOM is set.
func (t *Terminal) OriginMode() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedOriginMode()
}

// InsertMode reports whether IRM is set.
func (t *Terminal) InsertMode() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedInsertMode()
}

// NewlineMode reports whether LNM is set.
func (t *Terminal) NewlineMode() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedNewlineMode()
}

// ReverseVideo reports whether DECSCNM is set.
func (t *Terminal) ReverseVideo() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedReverseVideo()
}

// BracketedPaste reports whether bracketed paste mode is enabled.
func (t *Terminal) BracketedPaste() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedBracketedPaste()
}

// FocusEvents reports whether focus reporting is enabled.
func (t *Terminal) FocusEvents() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedFocusEvents()
}

// SGRMouse reports whether SGR mouse encoding is enabled.
func (t *Terminal) SGRMouse() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedSGRMouse()
}

// UTF8Mouse reports whether UTF-8 mouse encoding is enabled.
func (t *Terminal) UTF8Mouse() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedUTF8Mouse()
}

// SynchronizedOutput reports whether synchronized output (mode 2026) is on.
func (t *Terminal) SynchronizedOutput() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedSynchronizedOutput()
}

// ApplicationCursorKeys reports whether DECCKM is set. Input layers should
// encode cursor keys as SS3 sequences when true.
func (t *Terminal) ApplicationCursorKeys() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedApplicationCursorKeys()
}

// ApplicationKeypad reports whether DECKPAM (application keypad) is set.
func (t *Terminal) ApplicationKeypad() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedApplicationKeypad()
}

// AlternateScroll reports whether alternate-screen wheel scrolling (mode
// 1007) is enabled.
func (t *Terminal) AlternateScroll() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedAlternateScroll()
}

// KeyboardLocked reports whether KAM (ANSI mode 2) is set.
func (t *Terminal) KeyboardLocked() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedKeyboardLocked()
}

// MouseTracking returns the active mouse reporting mode.
func (t *Terminal) MouseTracking() MouseTracking {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.lockedMouseTracking()
}

// Print draws a rune.
func (t *Terminal) Print(r rune) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedPrint(r)
}

// PrintASCII consumes a run of printable ASCII bytes. It implements the
// optional ASCIIHandler interface so the parser can batch plain text.
func (t *Terminal) PrintASCII(data []byte) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedPrintASCII(data)
}

// Execute runs a C0 or C1 control.
func (t *Terminal) Execute(b byte) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedExecute(b)
}

// ESC dispatches an escape sequence.
func (t *Terminal) ESC(intermediates []byte, final byte) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lockedESC(intermediates, final)
}
