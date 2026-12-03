package govt

import "testing"

func TestGhosttyOSC133ClickAbsolute(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticFreshLineNewPrompt, "click_events=1")
	if got := term.SemanticClickMode(); got != SemanticClickAbsolute {
		t.Fatalf("click = %v", got)
	}
}

func TestGhosttyOSC133ClickRelative(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticFreshLineNewPrompt, "click_events=2")
	if got := term.SemanticClickMode(); got != SemanticClickRelative {
		t.Fatalf("click = %v", got)
	}
}

func TestGhosttyOSC133ClickZero(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticFreshLineNewPrompt, "click_events=0")
	if got := term.SemanticClickMode(); got != SemanticClickNone {
		t.Fatalf("click = %v", got)
	}
}

func TestGhosttyOSC133ClickCL(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticFreshLineNewPrompt, "cl=line")
	if got := term.SemanticClickMode(); got != SemanticClickLine {
		t.Fatalf("click = %v", got)
	}
}

func TestGhosttyOSC133ClickCLLine(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticFreshLineNewPrompt, "cl=line")
	if got := term.SemanticClickMode(); got != SemanticClickLine {
		t.Fatalf("click = %v", got)
	}
}

func TestGhosttyOSC133ClickPriority(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticFreshLineNewPrompt, "cl=line,click_events=1")
	if got := term.SemanticClickMode(); got != SemanticClickAbsolute {
		t.Fatalf("click = %v", got)
	}
}

func TestGhosttyOSC133ClickZeroFallback(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticFreshLineNewPrompt, "cl=line,click_events=0")
	if got := term.SemanticClickMode(); got != SemanticClickLine {
		t.Fatalf("click = %v", got)
	}
}

func TestGhosttyOSC133ClickNone(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticFreshLineNewPrompt, "")
	if got := term.SemanticClickMode(); got != SemanticClickNone {
		t.Fatalf("click = %v", got)
	}
}
