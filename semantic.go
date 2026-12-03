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

// Semantic returns the cursor's current semantic content.
func (t *Terminal) Semantic() SemanticContent { return t.screen.cursor.Semantic }

// RowPrompt returns the row's semantic prompt kind.
func (t *Terminal) RowPrompt(row int) SemanticPromptKind { return t.screen.HistoryRow(row).Prompt }
