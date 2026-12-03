package govt

import "testing"

func TestGhosttyOSC133NewCommand(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b]133;N;cl=line\x1b\\")
	if term.Semantic() != SemanticPrompt {
		t.Fatalf("semantic = %v", term.Semantic())
	}
	if term.SemanticClickMode() != SemanticClickLine {
		t.Fatalf("click = %v", term.SemanticClickMode())
	}
}

func TestGhosttyOSC133EndCommand(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b]133;A\x1b\\\x1b]133;B\x1b\\\x1b]133;C\x1b\\\x1b]133;D;0\x1b\\")
	if term.Semantic() != SemanticOutput {
		t.Fatalf("semantic = %v", term.Semantic())
	}
	if term.PromptMark() != 'D' {
		t.Fatalf("mark = %q", term.PromptMark())
	}
}
