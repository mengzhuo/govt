package govt

import "testing"

func TestGhosttyScreenPromptClickMoveBasic(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("hello")
	term.WriteString("\x1b[1;3H")
	if m := term.PromptClickMove(4, 0); m != (PromptMove{Right: 2}) {
		t.Fatalf("move = %+v", m)
	}
}

func TestGhosttyScreenPromptClickMoveNotInput(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("hello")
	term.SemanticPrompt(SemanticEndInputStartOutput)
	term.WriteString("\x1b[1;1H")
	if m := term.PromptClickMove(4, 0); m != (PromptMove{}) {
		t.Fatalf("move = %+v", m)
	}
}

func TestGhosttyScreenPromptClickMoveSkipNonInput(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("h")
	term.SemanticPrompt(SemanticEndInputStartOutput)
	term.WriteString("X")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("llo")
	term.WriteString("\x1b[1;3H")
	if m := term.PromptClickMove(5, 0); m != (PromptMove{Right: 2}) {
		t.Fatalf("move = %+v", m)
	}
}

func TestGhosttyScreenPromptClickMoveLeft(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("hello")
	term.WriteString("\x1b[1;7H")
	if m := term.PromptClickMove(3, 0); m != (PromptMove{Left: 3}) {
		t.Fatalf("move = %+v", m)
	}
}

func TestGhosttyScreenPromptClickSamePosition(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("hello")
	term.WriteString("\x1b[1;3H")
	if m := term.PromptClickMove(2, 0); m != (PromptMove{}) {
		t.Fatalf("move = %+v", m)
	}
}

func TestGhosttyScreenPromptClickDisabled(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.SetPromptClickEnabled(false)
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("hello")
	term.WriteString("\x1b[1;3H")
	if m := term.PromptClickMove(4, 0); m != (PromptMove{}) {
		t.Fatalf("disabled = %+v", m)
	}
	term.SetPromptClickEnabled(true)
	if m := term.PromptClickMove(4, 0); m != (PromptMove{Right: 2}) {
		t.Fatalf("enabled = %+v", m)
	}
}

func TestGhosttyScreenPromptClickSoftWrap(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("abcdefghij")
	term.WriteString("\x1b[1;3H")
	if m := term.PromptClickMove(1, 1); m != (PromptMove{Right: 9}) {
		t.Fatalf("move = %+v", m)
	}
}

func TestGhosttyScreenPromptClickHardWrap(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("hello\r\nworld")
	term.WriteString("\x1b[1;3H")
	if m := term.PromptClickMove(1, 1); m != (PromptMove{}) {
		t.Fatalf("move = %+v", m)
	}
}

func TestGhosttyScreenPromptClickRightSameLine(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("hello")
	term.WriteString("\x1b[1;3H")
	if m := term.PromptClickMove(15, 0); m != (PromptMove{Right: 5}) {
		t.Fatalf("move = %+v", m)
	}
}

func TestGhosttyScreenPromptClickRightAtEnd(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("hello")
	if m := term.PromptClickMove(15, 0); m != (PromptMove{}) {
		t.Fatalf("move = %+v", m)
	}
}

func TestGhosttyScreenPromptClickRightLower(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("hello")
	term.WriteString("\x1b[1;3H")
	if m := term.PromptClickMove(5, 1); m != (PromptMove{Right: 5}) {
		t.Fatalf("move = %+v", m)
	}
}

func TestGhosttyScreenPromptClickRightLowerEnd(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("hello")
	if m := term.PromptClickMove(5, 1); m != (PromptMove{}) {
		t.Fatalf("move = %+v", m)
	}
}

func TestGhosttyScreenPromptClickRightLastChar(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("hello")
	term.WriteString("\x1b[1;7H")
	if m := term.PromptClickMove(15, 0); m != (PromptMove{Right: 1}) {
		t.Fatalf("move = %+v", m)
	}
}

func TestGhosttyScreenPromptClickLeftSkip(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("h")
	term.SemanticPrompt(SemanticEndInputStartOutput)
	term.WriteString("X")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("llo")
	term.WriteString("\x1b[1;7H")
	if m := term.PromptClickMove(2, 0); m != (PromptMove{Left: 3}) {
		t.Fatalf("move = %+v", m)
	}
}

func TestGhosttyScreenPromptClickLeftSoftWrap(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("abcdefghij")
	term.WriteString("\x1b[2;2H")
	if m := term.PromptClickMove(2, 0); m != (PromptMove{Left: 9}) {
		t.Fatalf("move = %+v", m)
	}
}

func TestGhosttyScreenPromptClickLeftHardWrap(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("hello\r\nworld")
	term.WriteString("\x1b[2;5H")
	if m := term.PromptClickMove(2, 0); m != (PromptMove{Left: 4}) {
		t.Fatalf("move = %+v", m)
	}
}

func TestGhosttyScreenPromptClickNonContinuation(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("hello\r\n")
	term.SemanticPrompt(SemanticPromptStartAction)
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("world\r\n")
	term.SemanticPrompt(SemanticFreshLineNewPrompt)
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("again")
	term.WriteString("\x1b[2;1H")
	if m := term.PromptClickMove(2, 2); m != (PromptMove{Right: 5}) {
		t.Fatalf("move = %+v prompt=%v wrapped=%v cursor=%+v", m, term.RowPrompt(2), term.Screen().lines[1].Wrapped, term.Cursor())
	}
}

func TestGhosttyScreenPromptClickNoneOption(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.SemanticPromptOptions(SemanticPromptStartAction, "click_events=0")
	term.WriteString("> ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	term.WriteString("hello")
	term.WriteString("\x1b[1;3H")
	if m := term.PromptClickMove(4, 0); m != (PromptMove{}) {
		t.Fatalf("move = %+v", m)
	}
}
