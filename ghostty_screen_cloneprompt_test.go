package govt

import "testing"

func TestGhosttyScreenClonePrompt(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	term.SemanticPromptOptions(SemanticPromptStartAction, "cl=line")
	clone := term.CloneRows(0, 2)
	if p := clone.RowPrompt(0); p != SemanticPromptStartKind {
		t.Fatalf("prompt = %v", p)
	}
	if m := clone.SemanticClickMode(); m != SemanticClickLine {
		t.Fatalf("click = %v", m)
	}
}

func TestGhosttyScreenCloneRowIDs(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	term.WriteString("1\r\n2")
	before := term.Screen().lines[0].ID
	clone := term.CloneRows(0, 1)
	if got := clone.Screen().lines[0].ID; got != before {
		t.Fatalf("id = %d want %d", got, before)
	}
	if term.Screen().lines[0].ID != before {
		t.Fatal("source changed")
	}
}

func TestGhosttyScreenCloneClickNone(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	term.SemanticPromptOptions(SemanticPromptStartAction, "click_events=0")
	clone := term.CloneRows(0, 2)
	if got := clone.SemanticClickMode(); got != SemanticClickNone {
		t.Fatalf("click = %v", got)
	}
}
