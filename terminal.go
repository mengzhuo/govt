package govt

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"sync"

	"github.com/mengzhuo/govt/mode"
)

// Callbacks are optional notifications from the terminal. They run
// synchronously during the operation that emits them, while the terminal lock
// is held; they must not call Terminal or Screen methods.
type Callbacks struct {
	// Title is called when the window title (OSC 0/2) changes.
	Title func(string)
	// IconTitle is called when the icon title (OSC 0/1) changes.
	IconTitle func(string)
	// Bell is called on BEL.
	Bell func()
	// Clipboard is called when an application sets the clipboard (OSC 52).
	Clipboard func(selection string, data []byte)
	// ClipboardQuery returns clipboard contents for an OSC 52 query.
	ClipboardQuery func(selection string) ([]byte, bool)
	// Notification is called for OSC 9/777 desktop notifications.
	Notification func(title, body string)
	// Pwd is called when the working directory is reported (OSC 7).
	Pwd func(string)
	// ResizeRequest is called when the application asks for a different
	// screen width (DECCOLM). The host may resize its window and then call
	// Terminal.Resize.
	ResizeRequest func(cols, rows int)
	// SynchronizedOutput is called when mode 2026 changes. The host should
	// start rendering when on is true and commit the frame when it is false.
	SynchronizedOutput func(on bool)
	// CursorVisibility is called when DEC mode 25 changes the cursor's
	// visibility. Each actual transition calls it, including a hide/show pair
	// in a single Write whose net result is unchanged.
	CursorVisibility func(visible bool)
}

// Options configures a Terminal.
type Options struct {
	// Callbacks receives optional notifications.
	Callbacks Callbacks
	// ResponseWriter receives terminal responses (DA, DSR, DECRQSS, ...).
	// If nil, responses are buffered and can be read with TakeResponses.
	// Writes run while the terminal lock is held; the writer must not call
	// back into the Terminal or its Screens.
	ResponseWriter io.Writer
	// Cols and Rows are the initial screen size. Defaults are 80x24.
	Cols, Rows int
	// MaxScrollback is the number of primary-screen rows kept above the
	// viewport. Zero means the default of 1000; negative disables
	// scrollback.
	MaxScrollback int
	// DisableReflow turns off re-wrapping of the primary screen when the
	// column count changes.
	DisableReflow bool
	// SuppressXTVERSION drops the DCS >|govt reply. Useful for hosts whose
	// shell does not consume DCS replies.
	SuppressXTVERSION bool
}

const defaultScrollback = 1000

// Terminal is a VT-series terminal emulator: parser, screen state, modes,
// styles and scrollback.
//
// A Terminal is safe for concurrent use by multiple goroutines. Its exported
// methods synchronize on a lock shared with its Screens, so calls are
// serialized (a sequence of calls is not one atomic transaction; use Session
// for a consistent snapshot). Callbacks and ResponseWriter run synchronously
// while the terminal lock is held and must not call back into the Terminal.
type Terminal struct {
	cb                Callbacks
	out               io.Writer
	linkKeys          map[string]uint32
	hyperlinks        map[uint32]string
	screen            *Screen
	alt               *Screen
	links             []hyperlink // indexed by link id; index 0 reserved
	linkFree          []uint32
	linkCount         int
	linksSinceSweep   int
	linkLive          []bool
	linkSnapMu        sync.Mutex
	tabs              *Tabstops
	parser            *Parser
	primary           *Screen
	title             string
	pwd               string
	iconTitle         string
	titleStack        []string
	dcsBuf            []byte
	dcsInterm         []byte
	resp              bytes.Buffer
	dcsParams         CSIParams
	revision          uint64
	cols, rows        int
	viewportOffset    int
	palette           *Palette
	defaultBG         Color
	activeLink        uint32
	cursorColor       Color
	defaultFG         Color
	colorScheme       ColorScheme
	dcsFinal          byte
	suppressXTVERSION bool
	promptMark        byte
	visible           bool
	ansiKAM           bool
	ansiIRM           bool
	ansiSRM           bool
	ansiLNM           bool
	modifyOtherKeys   uint8
	kittyKeyboard     uint8
	decModes          [decModeCount]bool
	mu                sync.RWMutex
}

type hyperlink struct {
	id  string
	uri string
}

// New returns a terminal with the given options.
func New(opts Options) *Terminal {
	cols, rows := opts.Cols, opts.Rows
	if cols < 1 {
		cols = 80
	}
	if rows < 1 {
		rows = 24
	}
	maxSB := opts.MaxScrollback
	if maxSB == 0 {
		maxSB = defaultScrollback
	}
	if maxSB < 0 {
		maxSB = 0
	}

	t := &Terminal{
		cols:              cols,
		rows:              rows,
		out:               opts.ResponseWriter,
		cb:                opts.Callbacks,
		suppressXTVERSION: opts.SuppressXTVERSION,
		linkKeys:          make(map[string]uint32),
		cursorColor:       RGBColor(0xe5, 0xe5, 0xe5),
		colorScheme:       ColorSchemeDark,
		visible:           true,
		revision:          1,
	}
	t.primary = newScreen(cols, rows, maxSB)
	t.primary.mu = &t.mu
	t.primary.reflow = !opts.DisableReflow
	t.alt = newScreen(cols, rows, 0)
	t.alt.mu = &t.mu
	t.screen = t.primary
	t.defaultPalette()
	t.initModes()
	t.initTabs()
	t.parser = NewParser(terminalHandler{t})
	return t
}

// CloneRows returns a terminal containing a copy of rows top through bottom.
// The rows are copied, not shared, and the source terminal is unchanged.
func (t *Terminal) lockedCloneRows(top, bottom int) *Terminal {
	if top < 0 {
		top = 0
	}
	if bottom >= t.rows {
		bottom = t.rows - 1
	}
	count := bottom - top + 1
	if count < 0 {
		count = 0
	}
	rows := count
	if rows < 1 {
		rows = 1
	}
	c := New(Options{Cols: t.cols, Rows: rows, MaxScrollback: -1})
	for i := 0; i < count; i++ {
		src := t.screen.lines[top+i]
		dst := Row{Cells: append([]Cell(nil), src.Cells...), Wrapped: src.Wrapped, ID: src.ID, Gen: src.Gen, Styled: src.Styled, Blank: src.Blank, Dirty: src.Dirty, Prompt: src.Prompt, HasWide: src.HasWide}
		c.screen.lines[i] = dst
	}
	c.screen.cursor = Cursor{X: 0, Y: 0, Style: t.screen.cursor.Style, Blink: t.screen.cursor.Blink, Visible: true}
	c.screen.semanticClick = t.screen.semanticClick
	c.screen.promptClick = t.screen.promptClick
	c.links = append(c.links[:0], t.links...)
	c.linkFree = append(c.linkFree[:0], t.linkFree...)
	c.linkCount = t.linkCount
	c.linksSinceSweep = t.linksSinceSweep
	for key, id := range t.linkKeys {
		c.linkKeys[key] = id
	}
	return c
}

// DECCOLM switches between 80 and 132 columns when DEC mode 40 is enabled.
func (t *Terminal) lockedDECCOLM(cols int) {
	if !t.decMode(40) {
		t.setDECModeState(3, false)
		return
	}
	t.lockedResize(cols, t.rows)
	t.screen.cursor.PendingWrap = false
	t.setDECModeState(3, cols == 132)
}

// ClearHistory drops primary scrollback without changing active rows. The
// ring buffer and cell slices are kept for reuse; use ReleaseScrollback to
// return the memory.
func (t *Terminal) lockedClearHistory() {
	t.primary.clearScrollback(true)
	if t.viewportOffset > 0 {
		t.viewportOffset = 0
	}
}

// ReleaseScrollback drops primary scrollback and its reusable storage.
func (t *Terminal) lockedReleaseScrollback() {
	t.primary.releaseScrollback()
	if t.viewportOffset > 0 {
		t.viewportOffset = 0
	}
}

// ScrollbackBytes returns the current scrollback size in logical text bytes,
// including one newline per row. It is computed on demand and allocation-free.
func (t *Terminal) lockedScrollbackBytes() int { return t.primary.scrollbackBytes() }

// SetScrollbackMaxBytes changes the primary scrollback byte budget and trims
// existing history until it fits.
func (t *Terminal) lockedSetScrollbackMaxBytes(n int) {
	s := t.primary
	s.maxScrollbackBytes = n
	s.maxScrollbackBytesSet = true
	if n <= 0 {
		s.releaseScrollback()
		return
	}
	total := 0
	keep := s.scrollback.Len()
	for keep > 0 {
		size := historyRowTextLen(&s.scrollback.log, keep-1) + 2
		if total+size > n {
			break
		}
		total += size
		keep--
	}
	if keep == 0 {
		s.releaseScrollback()
		return
	}
	s.scrollback.KeepLast(keep, nil)
	s.rebuildScrollbackBytes()
}

// SetScrollbackMaxRows changes the row cap of the primary scrollback and
// trims existing history to fit.
func (t *Terminal) lockedSetScrollbackMaxRows(n int) {
	t.primary.maxScrollback = n
	if n <= 0 {
		t.primary.releaseScrollback()
	} else if t.primary.scrollback.Len() > n {
		t.primary.scrollback.KeepLast(n, nil)
	}
	if t.primary.maxScrollbackBytesSet {
		t.primary.rebuildScrollbackBytes()
	}
}

// Write feeds terminal output into the emulator.
func (t *Terminal) lockedWrite(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	beforeScreen := t.screen
	beforeLen := t.screen.lockedHistoryLen()
	t.parser.Write(p)
	if t.viewportOffset > 0 && t.screen == beforeScreen {
		t.viewportOffset += t.screen.lockedHistoryLen() - beforeLen
		t.clampViewport()
	}
	t.touch()
	return len(p), nil
}

// WriteString feeds a string into the emulator.
func (t *Terminal) lockedWriteString(s string) (int, error) {
	if len(s) == 0 {
		return 0, nil
	}
	beforeScreen := t.screen
	beforeLen := t.screen.lockedHistoryLen()
	t.parser.WriteString(s)
	if t.viewportOffset > 0 && t.screen == beforeScreen {
		t.viewportOffset += t.screen.lockedHistoryLen() - beforeLen
		t.clampViewport()
	}
	t.touch()
	return len(s), nil
}

// Size returns the screen size in cells.
func (t *Terminal) lockedSize() (cols, rows int) { return t.cols, t.rows }

// Revision returns a counter that changes whenever terminal output or visible
// configuration changes. Snapshots can use it to detect stale state.
func (t *Terminal) lockedRevision() uint64 { return t.revision }

func (t *Terminal) touch() {
	t.revision++
	if t.revision == 0 {
		t.revision = 1
	}
}

// ModeState is the read-only mode subset shared with input encoders.
type ModeState = mode.State

// ModeState returns the current input-relevant modes.
func (t *Terminal) lockedModeState() ModeState {
	return mode.State{
		ApplicationCursor: t.lockedApplicationCursorKeys(),
		ApplicationKeypad: t.lockedApplicationKeypad(),
		BracketedPaste:    t.lockedBracketedPaste(),
		FocusEvents:       t.lockedFocusEvents(),
		MouseTracking:     t.lockedMouseTracking(),
		SGRMouse:          t.lockedSGRMouse(),
		UTF8Mouse:         t.lockedUTF8Mouse(),
		AlternateScroll:   t.lockedAlternateScroll(),
		KittyKeyboard:     t.kittyKeyboard,
		ModifyOtherKeys:   t.modifyOtherKeys,
	}
}

// ColorScheme returns the reported color scheme.
func (t *Terminal) lockedColorScheme() ColorScheme { return t.colorScheme }

// SetColorScheme changes the reported color scheme.
func (t *Terminal) lockedSetColorScheme(s ColorScheme) { t.colorScheme = s; t.touch() }

// Visible reports whether the terminal is potentially visible.
func (t *Terminal) lockedVisible() bool { return t.visible }

// SetVisible changes the reported visibility state.
func (t *Terminal) lockedSetVisible(v bool) { t.visible = v; t.touch() }

// KittyKeyboard returns the active Kitty keyboard protocol flags.
func (t *Terminal) lockedKittyKeyboard() uint8 { return t.kittyKeyboard }

// ModifyOtherKeys returns the active xterm modifyOtherKeys level (0-2).
func (t *Terminal) lockedModifyOtherKeys() uint8 { return t.modifyOtherKeys }

func (t *Terminal) setKittyKeyboard(flags, mode int) {
	if flags < 0 {
		flags = 0
	}
	if flags > 0xff {
		flags = 0xff
	}
	switch mode {
	case 2:
		t.kittyKeyboard |= uint8(flags)
	case 3:
		t.kittyKeyboard &^= uint8(flags)
	default:
		t.kittyKeyboard = uint8(flags)
	}
	t.touch()
}

// CopyCursorFrom copies the cursor position, style, visibility, blink and
// active hyperlink from another terminal. The target screen size is not
// changed; out-of-range positions are clamped.
func (t *Terminal) lockedCopyCursorFrom(other *Terminal) {
	t.lockedCopyCursorFromHyperlink(other, true)
}

// CopyCursorFromHyperlink copies a cursor and optionally its active hyperlink.
func (t *Terminal) lockedCopyCursorFromHyperlink(other *Terminal, copyHyperlink bool) {
	if t == nil || other == nil {
		return
	}
	src := other.screen.cursor
	if src.X < 0 {
		src.X = 0
	}
	if src.X >= t.cols {
		src.X = t.cols - 1
	}
	if src.Y < 0 {
		src.Y = 0
	}
	if src.Y >= t.rows {
		src.Y = t.rows - 1
	}
	t.screen.cursor = src
	t.screen.pen = other.screen.pen
	if copyHyperlink && other.activeLink != 0 {
		link, ok := other.linkAt(other.activeLink)
		if ok {
			id := other.activeLink
			if _, exists := t.linkAt(id); !exists {
				id = t.allocLinkID()
			}
			t.setLink(id, link)
			t.activeLink = id
		} else {
			t.activeLink = 0
		}
	} else {
		t.activeLink = 0
	}
	t.touch()
}

// Screen returns the active screen.
func (t *Terminal) lockedScreen() *Screen { return t.screen }

// Cell returns the visible cell at (x, y).
func (t *Terminal) lockedCell(x, y int) Cell { return t.screen.lockedCell(x, y) }

// ScrollbackLen returns the number of retained rows above the viewport.
func (t *Terminal) lockedScrollbackLen() int { return t.screen.lockedScrollbackLen() }

// SetPalette replaces the 256-color palette.
func (t *Terminal) lockedSetPalette(p Palette) {
	t.palette = &p
	t.touch()
}

// SetDefaultColors sets the default foreground, background and cursor colors.
func (t *Terminal) lockedSetDefaultColors(fg, bg, cursor Color) {
	t.defaultFG, t.defaultBG, t.cursorColor = fg, bg, cursor
	t.touch()
}

// SetTitle sets the window title programmatically (the host may also receive
// OSC-driven titles through Callbacks.Title).
func (t *Terminal) lockedSetTitle(s string) {
	t.setTitle(s)
	t.touch()
}

// Cursor returns the active cursor state.
func (t *Terminal) lockedCursor() Cursor { return t.screen.cursor }

// UsingAltScreen reports whether the alternate screen is active.
func (t *Terminal) lockedUsingAltScreen() bool { return t.screen == t.alt }

// Title returns the current window title.
func (t *Terminal) lockedTitle() string { return t.title }

// IconTitle returns the current icon title.
func (t *Terminal) lockedIconTitle() string { return t.iconTitle }

// Pwd returns the working directory reported by OSC 7, if any.
func (t *Terminal) lockedPwd() string { return t.pwd }

// PromptMark returns the last OSC 133 prompt mark (A, B, C or D), or zero.
func (t *Terminal) lockedPromptMark() byte { return t.promptMark }

// PlainText returns the visible screen as plain text without trailing blanks.
func (t *Terminal) lockedPlainText() string {
	var b strings.Builder
	for y := 0; y < t.screen.rows; y++ {
		b.WriteString(t.screen.lockedLine(y))
		if y < t.screen.rows-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// TakeResponses returns and clears buffered terminal responses. Responses are
// only buffered when no ResponseWriter was configured.
func (t *Terminal) lockedTakeResponses() []byte {
	b := t.resp.Bytes()
	if len(b) == 0 {
		return nil
	}
	out := make([]byte, len(b))
	copy(out, b)
	t.resp.Reset()
	return out
}

// SetResponseWriter changes where terminal responses are written.
func (t *Terminal) lockedSetResponseWriter(w io.Writer) { t.out = w }

// SetCallbacks replaces the callback set.
func (t *Terminal) lockedSetCallbacks(cb Callbacks) { t.cb = cb }

// Resize changes the terminal size. The primary screen reflows wrapped text
// when the column count changes unless Options.DisableReflow was set; the
// alternate screen is only resized.
func (t *Terminal) lockedResize(cols, rows int) {
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	if t.decMode(2026) {
		t.setDECMode(2026, false)
	}
	if cols == t.cols && rows == t.rows {
		return
	}
	t.primary.resize(cols, rows)
	t.alt.resize(cols, rows)
	t.cols, t.rows = cols, rows
	t.resizeTabs()
	t.clampViewport()
	t.touch()
}

// ErrInvalidSize reports a zero or negative terminal dimension.
var ErrInvalidSize = errors.New("invalid terminal size")

// ResizeExact validates dimensions before mutating terminal state.
func (t *Terminal) lockedResizeExact(cols, rows int) error {
	if cols < 1 || rows < 1 {
		return ErrInvalidSize
	}
	t.lockedResize(cols, rows)
	return nil
}

// Reset performs a full terminal reset (RIS), preserving the size, palette
// and callbacks.
func (t *Terminal) lockedReset() {
	t.primary.reset()
	t.alt.reset()
	t.screen = t.primary
	t.initModes()
	t.initTabs()
	t.activeLink = 0
	clear(t.links)
	if len(t.links) > 0 {
		t.links = t.links[:1]
	}
	clear(t.linkKeys)
	clear(t.linkFree)
	t.linkFree = t.linkFree[:0]
	t.linkCount = 0
	t.linksSinceSweep = 0
	t.hyperlinks = nil
	t.promptMark = 0
	t.titleStack = nil
	t.dcsBuf = t.dcsBuf[:0]
	t.parser.Reset()
	t.resp.Reset()
	t.viewportOffset = 0
	t.kittyKeyboard = 0
	t.modifyOtherKeys = 0
	t.touch()
}

// softReset implements DECSTR (CSI ! p).
func (t *Terminal) softReset() {
	t.screen.cursorDefault = true
	t.screen.setCursor(0, 0)
	t.screen.setMargins(0, t.rows-1)
	t.screen.setLeftRightMargins(0, t.cols-1)
	t.screen.pen = Style{}
	t.screen.charsets = [4]Charset{}
	t.screen.gl = 0
	t.screen.ss = 0
	t.screen.cursor.Visible = true
	t.screen.cursor.Blink = t.screen.defaultCursorBlink
	t.screen.cursor.Style = t.screen.defaultCursorStyle
	t.setDECModeState(6, false)
	t.setDECModeState(7, true)
	t.setDECModeState(12, true)
	t.setDECModeState(25, true)
	t.setDECModeState(69, false)
	t.screen.scrollRect = false
	t.alt.scrollRect = false
	t.screen.left, t.screen.right = 0, t.cols-1
	t.alt.left, t.alt.right = 0, t.cols-1
	t.ansiKAM = false
	t.ansiIRM = false
	t.ansiSRM = false
	t.ansiLNM = false
}

func (t *Terminal) initModes() {
	t.decModes = [decModeCount]bool{}
	t.setDECModeState(2, true)
	t.setDECModeState(7, true)
	t.setDECModeState(12, true)
	t.setDECModeState(25, true)
	t.setDECModeState(2027, true)
	t.ansiKAM = false
	t.ansiIRM = false
	t.ansiSRM = false
	t.ansiLNM = false
}

func (t *Terminal) initTabs() {
	t.tabs = NewTabstops(t.cols, 8)
}

func (t *Terminal) resizeTabs() {
	t.tabs.Resize(t.cols)
}

func (t *Terminal) decMode(mode int) bool {
	return t.decModeState(mode)
}

func (t *Terminal) ansiMode(mode int) bool {
	switch mode {
	case 2:
		return t.ansiKAM
	case 4:
		return t.ansiIRM
	case 12:
		return t.ansiSRM
	case 20:
		return t.ansiLNM
	}
	return false
}

// DECMode reports whether DEC private mode mode is set.
func (t *Terminal) lockedDECMode(mode int) bool { return t.decMode(mode) }

// ANSIMode reports whether ANSI mode mode is set.
func (t *Terminal) lockedANSIMode(mode int) bool { return t.ansiMode(mode) }

// Autowrap reports whether DECAWM is set.
func (t *Terminal) lockedAutowrap() bool { return t.decMode(7) }

// OriginMode reports whether DECOM is set.
func (t *Terminal) lockedOriginMode() bool { return t.decMode(6) }

// InsertMode reports whether IRM is set.
func (t *Terminal) lockedInsertMode() bool { return t.ansiMode(4) }

// NewlineMode reports whether LNM is set.
func (t *Terminal) lockedNewlineMode() bool { return t.ansiMode(20) }

// ReverseVideo reports whether DECSCNM is set.
func (t *Terminal) lockedReverseVideo() bool { return t.decMode(5) }

// BracketedPaste reports whether bracketed paste mode is enabled.
func (t *Terminal) lockedBracketedPaste() bool { return t.decMode(2004) }

// FocusEvents reports whether focus reporting is enabled.
func (t *Terminal) lockedFocusEvents() bool { return t.decMode(1004) }

// SGRMouse reports whether SGR mouse encoding is enabled.
func (t *Terminal) lockedSGRMouse() bool { return t.decMode(1006) }

// UTF8Mouse reports whether UTF-8 mouse encoding is enabled.
func (t *Terminal) lockedUTF8Mouse() bool { return t.decMode(1005) }

// SynchronizedOutput reports whether synchronized output (mode 2026) is on.
func (t *Terminal) lockedSynchronizedOutput() bool { return t.decMode(2026) }

// ApplicationCursorKeys reports whether DECCKM is set. Input layers should
// encode cursor keys as SS3 sequences when true.
func (t *Terminal) lockedApplicationCursorKeys() bool { return t.decMode(1) }

// ApplicationKeypad reports whether DECKPAM (application keypad) is set.
func (t *Terminal) lockedApplicationKeypad() bool { return t.decMode(66) }

// AlternateScroll reports whether alternate-screen wheel scrolling (mode
// 1007) is enabled.
func (t *Terminal) lockedAlternateScroll() bool { return t.decMode(1007) }

// KeyboardLocked reports whether KAM (ANSI mode 2) is set.
func (t *Terminal) lockedKeyboardLocked() bool { return t.ansiMode(2) }

// MouseTracking is the active mouse reporting mode.
type MouseTracking = mode.MouseTracking

const (
	MouseTrackingOff    = mode.MouseTrackingOff
	MouseTrackingX10    = mode.MouseTrackingX10
	MouseTrackingButton = mode.MouseTrackingButton
	MouseTrackingDrag   = mode.MouseTrackingDrag
	MouseTrackingAny    = mode.MouseTrackingAny
)

// MouseTracking returns the active mouse reporting mode.
func (t *Terminal) lockedMouseTracking() MouseTracking {
	switch {
	case t.decMode(1003):
		return MouseTrackingAny
	case t.decMode(1002):
		return MouseTrackingDrag
	case t.decMode(1000), t.decMode(1015):
		return MouseTrackingButton
	case t.decMode(9):
		return MouseTrackingX10
	default:
		return MouseTrackingOff
	}
}

func (t *Terminal) ansiModeSupported(mode int) bool {
	switch mode {
	case 2, 4, 12, 20:
		return true
	}
	return false
}

// setANSIMode implements SM/RM.
func (t *Terminal) setANSIMode(mode int, on bool) {
	switch mode {
	case 2: // KAM
		t.ansiKAM = on
	case 4: // IRM
		t.ansiIRM = on
	case 12: // SRM
		t.ansiSRM = on
	case 20: // LNM
		t.ansiLNM = on
	}
}

// setCursorVisible applies DEC mode 25 and reports only actual visibility
// transitions. It runs under the terminal lock, like all callbacks.
func (t *Terminal) setCursorVisible(visible bool) {
	if t.screen.cursor.Visible == visible {
		return
	}
	if t.cb.CursorVisibility != nil {
		t.cb.CursorVisibility(visible)
	}
	t.screen.cursor.Visible = visible
}

// setDECMode implements DECSET/DECRST.
func (t *Terminal) setDECMode(mode int, on bool) {
	id, ok := decModeIndex(mode)
	if !ok {
		return
	}
	was := t.decModes[id]
	t.decModes[id] = on

	switch mode {
	case 3: // DECCOLM
		t.screen.eraseDisplay(2, t.screen.eraseStyle())
		t.screen.setMargins(0, t.rows-1)
		t.screen.setCursor(0, 0)
		width := 80
		if on {
			width = 132
		}
		if t.cb.ResizeRequest != nil {
			t.cb.ResizeRequest(width, t.rows)
		}
	case 5: // DECSCNM: renderer reads the mode
	case 6: // DECOM
		t.screen.setCursor(0, 0)
	case 7: // DECAWM
		// Disabling wraparound preserves any pending wrap already set.
	case 12: // cursor blink
		t.screen.cursor.Blink = on
	case 2026:
		if was != on && t.cb.SynchronizedOutput != nil {
			t.cb.SynchronizedOutput(on)
		}
	case 25: // DECTCEM
		t.setCursorVisible(on)
	case 47:
		t.useAltScreen(on, false, false)
	case 1047:
		t.useAltScreen(on, true, false)
	case 1048:
		if on {
			t.screen.saveCursor(t.decMode(6))
		} else {
			if origin, ok := t.screen.restoreCursor(); ok {
				t.setDECModeState(6, origin)
			}
		}
	case 1049:
		if on && !was {
			t.useAltScreen(true, true, true)
		} else if !on && was {
			t.useAltScreen(false, false, true)
		}
	case 69: // DECLRMM
		t.screen.scrollRect = on
		t.alt.scrollRect = on
		if !on {
			t.screen.left, t.screen.right = 0, t.cols-1
			t.alt.left, t.alt.right = 0, t.cols-1
		}
	}
}

func (t *Terminal) useAltScreen(on, clear, saveCursor bool) {
	t.viewportOffset = 0
	savedCursor := t.primary.cursor
	savedPen := t.primary.pen
	if on {
		if t.screen == t.alt {
			if clear {
				t.alt.eraseDisplay(2, t.alt.eraseStyle())
				t.alt.setCursor(0, 0)
			}
			return
		}
		if saveCursor {
			t.primary.saveCursor(t.decMode(6))
		}
		if t.alt.cols != t.cols || t.alt.rows != t.rows {
			t.alt.resize(t.cols, t.rows)
		}
		t.screen = t.alt
		if clear {
			t.alt.eraseDisplay(2, t.alt.eraseStyle())
		}
		t.alt.cursor = savedCursor
		t.alt.pen = savedPen
		return
	}
	if t.screen != t.alt {
		return
	}
	if !saveCursor {
		t.primary.cursor.X = t.alt.cursor.X
		t.primary.cursor.Y = t.alt.cursor.Y
		t.primary.cursor.PendingWrap = t.alt.cursor.PendingWrap
	}
	t.screen = t.primary
	if saveCursor {
		if origin, ok := t.primary.restoreCursor(); ok {
			t.setDECModeState(6, origin)
		}
	}
	t.primary.cursor.PendingWrap = false
	if clear {
		// 1047 clears the alternate screen on exit.
		t.alt.eraseDisplay(2, t.alt.eraseStyle())
	}
}

// ---------------------------------------------------------------------------
// Handler implementation

// Print draws a rune.
func (t *Terminal) lockedPrint(r rune) {
	t.screen.print(r, printOptions{
		autowrap: t.decMode(7),
		insert:   t.ansiMode(4),
		link:     t.activeLink,
		grapheme: t.decMode(2027),
	})
}

// PrintASCII consumes a run of printable ASCII bytes. It implements the
// optional ASCIIHandler interface so the parser can batch plain text.
func (t *Terminal) lockedPrintASCII(data []byte) {
	if len(data) == 0 {
		return
	}
	s := t.screen
	opt := printOptions{
		autowrap: t.decMode(7),
		insert:   t.ansiMode(4),
		link:     t.activeLink,
		grapheme: t.decMode(2027),
	}
	if opt.insert || s.ss != 0 || s.extendNext || s.lastRI || s.charsets[s.gl] != CharsetASCII {
		for _, b := range data {
			s.print(rune(b), opt)
		}
		return
	}
	s.printASCII(data, opt)
}

func (t *Terminal) cursorBack(n int) {
	s := t.screen
	s.breakCluster()
	if n < 1 {
		n = 1
	}
	startedLeft := s.cursor.X == s.left && s.cursor.Y == 0
	if s.cursor.PendingWrap {
		s.cursor.PendingWrap = false
		if !t.decMode(45) && !t.decMode(1045) && s.cursor.X > s.left {
			s.cursor.X--
		}
		n--
	}
	for n > 0 {
		if s.cursor.X > s.left {
			s.cursor.X--
			n--
			continue
		}
		if t.decMode(1045) {
			if s.cursor.Y < s.top {
				s.cursor.Y = 0
				s.cursor.X = 0
				break
			}
			if s.cursor.Y > s.top {
				s.cursor.Y--
			} else {
				s.cursor.Y = s.bottom
			}
			s.cursor.X = s.right
			n--
			continue
		}
		if startedLeft && t.decMode(45) && s.cursor.Y == 0 && s.cursor.X == s.left && s.top > 0 {
			s.cursor.Y = s.top
			s.cursor.X = s.left
			n--
			continue
		}
		if t.decMode(45) && s.cursor.Y > s.top && s.lines[s.cursor.Y-1].Wrapped {
			s.cursor.Y--
			s.cursor.X = s.right
			n--
			continue
		}
		break
	}
	s.cursor.PendingWrap = false
}

// Execute runs a C0 or C1 control.
func (t *Terminal) lockedExecute(b byte) {
	s := t.screen
	switch b {
	case 0x07:
		if t.cb.Bell != nil {
			t.cb.Bell()
		}
	case 0x08: // BS
		t.cursorBack(1)
	case 0x09: // HT
		s.tabForward(1, t.tabs)
	case 0x0a, 0x0b, 0x0c: // LF, VT, FF
		if t.ansiMode(20) {
			s.carriageReturn(t.decMode(6))
		}
		s.lineFeed()
	case 0x0d: // CR
		s.carriageReturn(t.decMode(6))
	case 0x0e: // SO
		s.selectGL(1)
	case 0x0f: // SI
		s.selectGL(0)
	case 0x84: // IND
		s.index()
	case 0x85: // NEL
		s.nextLine()
	case 0x88: // HTS
		t.tabs.Set(s.cursor.X)
	case 0x8d: // RI
		s.reverseIndex()
	}
}

// ESC dispatches an escape sequence.
func (t *Terminal) lockedESC(intermediates []byte, final byte) {
	s := t.screen
	if t.escIntermediate(s, intermediates, final) {
		return
	}

	switch final {
	case '7':
		s.saveCursor(t.decMode(6))
	case '8':
		if origin, ok := s.restoreCursor(); ok {
			t.setDECModeState(6, origin)
		}
	case '=':
		t.setDECModeState(66, true)
	case '>':
		t.setDECModeState(66, false)
	case '6':
		s.lockedBackIndex()
	case '9':
		s.lockedForwardIndex()
	case 'D':
		s.index()
	case 'E':
		s.nextLine()
	case 'H':
		t.tabs.Set(s.cursor.X)
	case 'M':
		s.reverseIndex()
	case 'N':
		s.singleShift(2)
	case 'O':
		s.singleShift(3)
	case 'Z':
		t.respondDA1()
	case 'c':
		t.lockedReset()
	case 'n':
		s.selectGL(2)
	case 'o':
		s.selectGL(3)
	case '|':
		s.selectGL(3)
	case '}':
		s.selectGL(2)
	case '~':
		s.selectGL(1)
	}
}

func (t *Terminal) escIntermediate(s *Screen, intermediates []byte, final byte) bool {
	if len(intermediates) != 1 {
		return false
	}
	switch intermediates[0] {
	case '(', ')', '*', '+':
		slot := int(intermediates[0] - '(')
		if cs, ok := DesignateCharset(final); ok {
			s.setCharset(slot, cs)
		}
		return true
	case '#':
		if final == '8' {
			t.decAlign()
		}
		return true
	case '%', ' ', '"':
		return true
	}
	return false
}

func (t *Terminal) decAlign() {
	s := t.screen
	s.setMargins(0, s.rows-1)
	s.setLeftRightMargins(0, s.cols-1)
	t.setDECModeState(6, false)
	for y := 0; y < s.rows; y++ {
		for x := 0; x < s.cols; x++ {
			s.lines[y].Cells[x] = Cell{Rune: 'E', Style: s.pen}
		}
		s.lines[y].Wrapped = false
		s.markDirty(y)
	}
	s.setCursor(0, 0)
}

// APCStart implements Handler.
func (t *Terminal) APCStart() {}

// APCData implements Handler.
func (t *Terminal) APCData(byte) {}

// APCEnd implements Handler.
func (t *Terminal) APCEnd() {}

func (t *Terminal) respond(s string) {
	if t.out != nil {
		_, _ = io.WriteString(t.out, s)
		return
	}
	t.resp.WriteString(s)
}

func (t *Terminal) respondDA1() {
	t.respond(DAPrimary{}.Encode())
}

func (t *Terminal) resolvePalette(c Color) (uint8, uint8, uint8) {
	if c.IsDefault() {
		c = t.defaultFG
	}
	if c.IsPalette() {
		c = t.palette[c.PaletteIndex()]
	}
	if c.IsRGB() {
		return c.RGB()
	}
	return 0, 0, 0
}
