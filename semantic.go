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
func (t *Terminal) SemanticPrompt(action SemanticAction) {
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
func (t *Terminal) SemanticPromptOptions(action SemanticAction, options string) {
	t.SemanticPrompt(action)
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
func (t *Terminal) SemanticClickMode() SemanticClickMode { return t.screen.semanticClick }

// SetPromptClickEnabled toggles semantic prompt click-to-move.
func (t *Terminal) SetPromptClickEnabled(v bool) { t.screen.promptClick = v }

// SetProtectedMode sets the DECSCA protection mode and cursor state.
func (t *Terminal) SetProtectedMode(m ProtectedMode) { t.screen.setProtectedMode(m) }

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
func (t *Terminal) PromptClickMove(x, y int) PromptMove {
	s := t.screen
	if !s.promptClick || s.cursor.Semantic != SemanticInput {
		return PromptMove{}
	}
	if y < s.cursor.Y {
		wrapped := true
		for yy := y; yy < s.cursor.Y; yy++ {
			if !s.lines[yy].Wrapped {
				wrapped = false
				break
			}
		}
		if !wrapped {
			n := 0
			for cx := 0; cx < s.cursor.X; cx++ {
				if s.lines[s.cursor.Y].Cells[cx].Semantic == SemanticInput {
					n++
				}
			}
			return PromptMove{Left: n}
		}
		n := 0
		for cx := x; cx < s.cols; cx++ {
			if s.lines[y].Cells[cx].Semantic == SemanticInput {
				n++
			}
		}
		for yy := y + 1; yy < s.cursor.Y; yy++ {
			for cx := 0; cx < s.cols; cx++ {
				if s.lines[yy].Cells[cx].Semantic == SemanticInput {
					n++
				}
			}
		}
		for cx := 0; cx < s.cursor.X; cx++ {
			if s.lines[s.cursor.Y].Cells[cx].Semantic == SemanticInput {
				n++
			}
		}
		return PromptMove{Left: n}
	}
	if x < 0 || x >= s.cols {
		return PromptMove{}
	}
	lastInput := func(yy int) int {
		last := -1
		for cx := 0; cx < s.cols; cx++ {
			if s.lines[yy].Cells[cx].Semantic == SemanticInput {
				last = cx
			}
		}
		return last
	}
	if y > s.cursor.Y {
		wrapped := true
		for yy := s.cursor.Y; yy < y; yy++ {
			if !s.lines[yy].Wrapped {
				wrapped = false
				break
			}
		}
		if !wrapped {
			if s.lines[y].Prompt != SemanticPromptStartKind {
				for cx := 0; cx < s.cols; cx++ {
					if s.lines[y].Cells[cx].Semantic == SemanticInput {
						return PromptMove{}
					}
				}
			}
			if last := lastInput(s.cursor.Y); last >= 0 {
				y = s.cursor.Y
				x = last + 1
			} else {
				return PromptMove{}
			}
		}
	}
	if y == s.cursor.Y && x < s.cursor.X {
		n := 0
		for cx := x; cx < s.cursor.X; cx++ {
			if s.lines[y].Cells[cx].Semantic == SemanticInput {
				n++
			}
		}
		return PromptMove{Left: n}
	}
	if y == s.cursor.Y {
		last := lastInput(y)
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
	if y > s.cursor.Y {
		n := 0
		for cx := s.cursor.X + 1; cx < s.cols; cx++ {
			if s.lines[s.cursor.Y].Cells[cx].Semantic == SemanticInput {
				n++
			}
		}
		for yy := s.cursor.Y; yy < y; yy++ {
			if !s.lines[yy].Wrapped {
				return PromptMove{}
			}
			if yy+1 < y {
				for cx := 0; cx < s.cols; cx++ {
					if s.lines[yy+1].Cells[cx].Semantic == SemanticInput {
						n++
					}
				}
			}
		}
		for cx := 0; cx <= x; cx++ {
			if s.lines[y].Cells[cx].Semantic == SemanticInput {
				n++
			}
		}
		return PromptMove{Right: n}
	}
	if x == s.cursor.X {
		return PromptMove{}
	}
	if x > s.cursor.X {
		n := 0
		for cx := s.cursor.X + 1; cx <= x; cx++ {
			if s.lines[y].Cells[cx].Semantic == SemanticInput {
				n++
			}
		}
		return PromptMove{Right: n}
	}
	n := 0
	for cx := x; cx < s.cursor.X; cx++ {
		if s.lines[y].Cells[cx].Semantic == SemanticInput {
			n++
		}
	}
	return PromptMove{Left: n}
}

// CursorIsAtPrompt reports whether the cursor row is a semantic prompt.
func (t *Terminal) CursorIsAtPrompt() bool {
	return t.screen == t.primary && t.screen.lines[t.screen.cursor.Y].Prompt != SemanticPromptNone
}

// Semantic returns the cursor's current semantic content.
func (t *Terminal) Semantic() SemanticContent { return t.screen.cursor.Semantic }

// RowPrompt returns the row's semantic prompt kind.
func (t *Terminal) RowPrompt(row int) SemanticPromptKind {
	r, ok := t.screen.historyRow(row)
	if !ok {
		return SemanticPromptNone
	}
	return r.Prompt
}
