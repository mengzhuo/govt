package govt

import "strings"

// SemanticAction selects a semantic prompt transition.
type SemanticAction uint8

const (
	SemanticFreshLineNewPrompt SemanticAction = iota
	SemanticPromptStartAction
	SemanticEndPromptStartInput
	SemanticEndPromptStartInputEOL
	SemanticEndInputStartOutput
)

// SemanticPrompt applies an OSC 133-style semantic prompt transition.
func (t *Terminal) lockedSemanticPrompt(action SemanticAction) {
	s := t.screen
	switch action {
	case SemanticFreshLineNewPrompt:
		s.cursor.Semantic = SemanticPrompt
		s.lines[s.cursor.Y].Prompt = SemanticPromptStartKind
	case SemanticPromptStartAction:
		s.cursor.Semantic = SemanticPrompt
		if s.cursor.Y > 0 {
			s.lines[s.cursor.Y].Prompt = SemanticPromptContinuation
		} else {
			s.lines[s.cursor.Y].Prompt = SemanticPromptStartKind
		}
	case SemanticEndPromptStartInput:
		s.cursor.Semantic = SemanticInput
	case SemanticEndPromptStartInputEOL:
		s.cursor.Semantic = SemanticOutput
		s.lines[s.cursor.Y].Prompt = SemanticPromptNone
	case SemanticEndInputStartOutput:
		s.cursor.Semantic = SemanticOutput
		if s.cursor.X == 0 {
			s.lines[s.cursor.Y].Prompt = SemanticPromptNone
		}
	}
}

// SemanticClickMode is the OSC 133 click-to-move mode.
type SemanticClickMode uint8

const (
	SemanticClickNone SemanticClickMode = iota
	SemanticClickLine
	SemanticClickAbsolute
	SemanticClickRelative
)

// SemanticPromptOptions applies a semantic prompt transition with OSC 133
// click options such as cl=line and click_events=1.
func (t *Terminal) lockedSemanticPromptOptions(action SemanticAction, options string) {
	t.lockedSemanticPrompt(action)
	click := SemanticClickNone
	for _, part := range strings.Split(options, ";") {
		for _, kv := range strings.Split(part, ",") {
			switch kv {
			case "cl=line":
				click = SemanticClickLine
			case "click_events=0":
				if click != SemanticClickLine {
					click = SemanticClickNone
				}
			case "click_events=1":
				click = SemanticClickAbsolute
			case "click_events=2":
				click = SemanticClickRelative
			}
		}
	}
	if action == SemanticPromptStartAction && (strings.Contains(options, "k=c") || strings.Contains(options, "k=s")) {
		t.screen.lines[t.screen.cursor.Y].Prompt = SemanticPromptContinuation
	}
	if action == SemanticPromptStartAction && strings.Contains(options, "k=i") {
		t.screen.lines[t.screen.cursor.Y].Prompt = SemanticPromptStartKind
	}
	t.screen.semanticClick = click
	t.screen.promptClick = click != SemanticClickNone
}

// SemanticClickMode returns the current OSC 133 click mode.
func (t *Terminal) lockedSemanticClickMode() SemanticClickMode { return t.screen.semanticClick }

// SetPromptClickEnabled toggles semantic prompt click-to-move.
func (t *Terminal) lockedSetPromptClickEnabled(v bool) { t.screen.promptClick = v }

// SetProtectedMode sets the DECSCA protection mode and cursor state.
func (t *Terminal) lockedSetProtectedMode(m ProtectedMode) { t.screen.setProtectedMode(m) }

func (s *Screen) setProtectedMode(m ProtectedMode) {
	s.protectedMode = m
	s.cursor.Protected = m != ProtectedOff
}

func (s *Screen) clearCellsErase(y, x0, x1 int, style Style) {
	s.clearCellsEraseForce(y, x0, x1, style, false)
}

func (s *Screen) clearCellsEraseForce(y, x0, x1 int, style Style, force bool) {
	if !force && s.protectedMode != ProtectedISO {
		s.clearCells(y, x0, x1, style)
		return
	}
	if y < 0 || y >= s.rows {
		return
	}
	if x0 < 0 {
		x0 = 0
	}
	if x1 >= s.cols {
		x1 = s.cols - 1
	}
	for x := x0; x <= x1; x++ {
		if s.lines[y].Cells[x].Protected {
			continue
		}
		s.lines[y].Cells[x] = Cell{Style: style}
	}
}

// PromptMove describes a semantic prompt click adjustment.
type PromptMove struct {
	Left, Right int
}

// PromptClickMove returns how many input cells to move left or right to reach
// a click at (x,y). It only acts when the cursor is in input mode.
func (t *Terminal) lockedPromptClickMove(x, y int) PromptMove {
	s := t.screen
	if !s.promptClick || s.cursor.Semantic != SemanticInput {
		return PromptMove{}
	}
	if y < s.cursor.Y {
		return s.promptMoveAbove(x, y)
	}
	if x < 0 || x >= s.cols {
		return PromptMove{}
	}
	if y > s.cursor.Y {
		var ok bool
		x, y, ok = s.promptLowerTarget(x, y)
		if !ok {
			return PromptMove{}
		}
	}
	if y == s.cursor.Y {
		if x < s.cursor.X {
			return s.promptLeftOnRow(x, y)
		}
		return s.promptRightOnRow(x, y)
	}
	return s.promptMoveBelow(x, y)
}

func (s *Screen) rowsWrapped(start, end int) bool {
	for yy := start; yy < end; yy++ {
		if !s.lines[yy].Wrapped {
			return false
		}
	}
	return true
}

func (s *Screen) countInput(y, from, to int) int {
	n := 0
	for cx := from; cx < to; cx++ {
		if s.lines[y].Cells[cx].Semantic == SemanticInput {
			n++
		}
	}
	return n
}

func (s *Screen) lastInputCell(yy int) int {
	last := -1
	for cx := 0; cx < s.cols; cx++ {
		if s.lines[yy].Cells[cx].Semantic == SemanticInput {
			last = cx
		}
	}
	return last
}

func (s *Screen) promptMoveAbove(x, y int) PromptMove {
	if !s.rowsWrapped(y, s.cursor.Y) {
		return PromptMove{Left: s.countInput(s.cursor.Y, 0, s.cursor.X)}
	}
	n := s.countInput(y, x, s.cols)
	for yy := y + 1; yy < s.cursor.Y; yy++ {
		n += s.countInput(yy, 0, s.cols)
	}
	n += s.countInput(s.cursor.Y, 0, s.cursor.X)
	return PromptMove{Left: n}
}

func (s *Screen) promptLowerTarget(x, y int) (int, int, bool) {
	if s.rowsWrapped(s.cursor.Y, y) {
		return x, y, true
	}
	if s.lines[y].Prompt != SemanticPromptStartKind {
		for cx := 0; cx < s.cols; cx++ {
			if s.lines[y].Cells[cx].Semantic == SemanticInput {
				return 0, 0, false
			}
		}
	}
	if last := s.lastInputCell(s.cursor.Y); last >= 0 {
		return last + 1, s.cursor.Y, true
	}
	return 0, 0, false
}

func (s *Screen) promptLeftOnRow(x, y int) PromptMove {
	return PromptMove{Left: s.countInput(y, x, s.cursor.X)}
}

func (s *Screen) promptRightOnRow(x, y int) PromptMove {
	last := s.lastInputCell(y)
	if last < s.cursor.X {
		return PromptMove{}
	}
	if x > last+1 {
		x = last + 1
	}
	if x == s.cursor.X {
		return PromptMove{}
	}
	n := 0
	for cx := s.cursor.X + 1; cx <= x; cx++ {
		if cx < s.cols && s.lines[y].Cells[cx].Semantic == SemanticInput {
			n++
		}
		if cx == last+1 {
			n++
		}
	}
	return PromptMove{Right: n}
}

func (s *Screen) promptMoveBelow(x, y int) PromptMove {
	n := s.countInput(s.cursor.Y, s.cursor.X+1, s.cols)
	for yy := s.cursor.Y; yy < y; yy++ {
		if !s.lines[yy].Wrapped {
			return PromptMove{}
		}
		if yy+1 < y {
			n += s.countInput(yy+1, 0, s.cols)
		}
	}
	n += s.countInput(y, 0, x+1)
	return PromptMove{Right: n}
}

// CursorIsAtPrompt reports whether the cursor row is a semantic prompt.
func (t *Terminal) lockedCursorIsAtPrompt() bool {
	return t.screen == t.primary && t.screen.lines[t.screen.cursor.Y].Prompt != SemanticPromptNone
}

// Semantic returns the cursor's current semantic content.
func (t *Terminal) lockedSemantic() SemanticContent { return t.screen.cursor.Semantic }

// RowPrompt returns the row's semantic prompt kind.
func (t *Terminal) lockedRowPrompt(row int) SemanticPromptKind {
	s := t.screen
	if row < 0 || row >= s.lockedHistoryLen() {
		return SemanticPromptNone
	}
	if row < s.scrollback.Len() {
		return SemanticPromptKind(s.scrollback.metaAt(row).Prompt)
	}
	return s.lines[row-s.scrollback.Len()].Prompt
}
