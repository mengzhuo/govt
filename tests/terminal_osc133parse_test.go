package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestOSC133ParserA(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b]133;A;click_events=1\x1b\\")
	if term.Semantic() != SemanticPrompt {
		t.Fatalf("semantic = %v", term.Semantic())
	}
	if term.SemanticClickMode() != SemanticClickAbsolute {
		t.Fatalf("click = %v", term.SemanticClickMode())
	}
}

func TestOSC133ParserBC(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b]133;A\x1b\\")
	term.WriteString("\x1b]133;B\x1b\\")
	if term.Semantic() != SemanticInput {
		t.Fatalf("B semantic = %v", term.Semantic())
	}
	term.WriteString("\x1b]133;C\x1b\\")
	if term.Semantic() != SemanticOutput {
		t.Fatalf("C semantic = %v", term.Semantic())
	}
}
