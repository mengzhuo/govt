package govt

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
		s.lines[s.cursor.Y].Prompt = SemanticPromptNone
	case SemanticEndPromptStartInputEOL, SemanticEndInputStartOutput:
		s.cursor.Semantic = SemanticOutput
		s.lines[s.cursor.Y].Prompt = SemanticPromptNone
	}
}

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

// Semantic returns the cursor's current semantic content.
func (t *Terminal) Semantic() SemanticContent { return t.screen.cursor.Semantic }

// RowPrompt returns the row's semantic prompt kind.
func (t *Terminal) RowPrompt(row int) SemanticPromptKind { return t.screen.HistoryRow(row).Prompt }
