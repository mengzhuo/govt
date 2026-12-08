package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalCursorAtPrompt(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	if term.CursorIsAtPrompt() {
		t.Fatal("initial prompt")
	}
	term.SemanticPrompt(SemanticPromptStartAction)
	if !term.CursorIsAtPrompt() {
		t.Fatal("prompt not detected")
	}
	term.WriteString("$ ")
	term.SemanticPrompt(SemanticEndPromptStartInput)
	if !term.CursorIsAtPrompt() {
		t.Fatal("input not prompt")
	}
	term.WriteString("ls")
	term.SemanticPrompt(SemanticEndInputStartOutput)
	if !term.CursorIsAtPrompt() {
		t.Fatal("output row not prompt")
	}
	term.WriteString("\r\n")
	if term.CursorIsAtPrompt() {
		t.Fatal("new row is prompt")
	}
}

func TestTerminalCursorAtPromptAlt(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 2})
	term.SemanticPrompt(SemanticPromptStartAction)
	if !term.CursorIsAtPrompt() {
		t.Fatal("primary not prompt")
	}
	term.WriteString("\x1b[?1049h")
	if term.CursorIsAtPrompt() {
		t.Fatal("alt is prompt")
	}
	term.SemanticPrompt(SemanticPromptStartAction)
	if term.CursorIsAtPrompt() {
		t.Fatal("alt prompt detected")
	}
}
