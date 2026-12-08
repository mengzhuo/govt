package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestOSC133ClickAbsolute(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticFreshLineNewPrompt, "click_events=1")
	if got := term.SemanticClickMode(); got != SemanticClickAbsolute {
		t.Fatalf("click = %v", got)
	}
}

func TestOSC133ClickRelative(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticFreshLineNewPrompt, "click_events=2")
	if got := term.SemanticClickMode(); got != SemanticClickRelative {
		t.Fatalf("click = %v", got)
	}
}

func TestOSC133ClickZero(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticFreshLineNewPrompt, "click_events=0")
	if got := term.SemanticClickMode(); got != SemanticClickNone {
		t.Fatalf("click = %v", got)
	}
}

func TestOSC133ClickCL(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticFreshLineNewPrompt, "cl=line")
	if got := term.SemanticClickMode(); got != SemanticClickLine {
		t.Fatalf("click = %v", got)
	}
}

func TestOSC133ClickCLLine(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticFreshLineNewPrompt, "cl=line")
	if got := term.SemanticClickMode(); got != SemanticClickLine {
		t.Fatalf("click = %v", got)
	}
}

func TestOSC133ClickPriority(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticFreshLineNewPrompt, "cl=line,click_events=1")
	if got := term.SemanticClickMode(); got != SemanticClickAbsolute {
		t.Fatalf("click = %v", got)
	}
}

func TestOSC133ClickZeroFallback(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticFreshLineNewPrompt, "cl=line,click_events=0")
	if got := term.SemanticClickMode(); got != SemanticClickLine {
		t.Fatalf("click = %v", got)
	}
}

func TestOSC133ClickNone(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SemanticPromptOptions(SemanticFreshLineNewPrompt, "")
	if got := term.SemanticClickMode(); got != SemanticClickNone {
		t.Fatalf("click = %v", got)
	}
}
