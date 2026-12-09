package selection

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func TestGhosttyScreenSelectLineSemanticPromptInput(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 5})
	term.SemanticPrompt(govt.SemanticFreshLineNewPrompt)
	term.WriteString("$>")
	term.SemanticPrompt(govt.SemanticEndPromptStartInput)
	term.WriteString("command")
	prompt := SelectLineBoundary(term, Point{Row: 0, Col: 0})
	if prompt == nil || prompt.TextTrim(term, false) != "$>" {
		t.Fatalf("prompt = %v", prompt)
	}
	input := SelectLineBoundary(term, Point{Row: 0, Col: 5})
	if input == nil || input.TextTrim(term, false) != "command" {
		t.Fatalf("input = %v", input)
	}
}

func TestGhosttyScreenSelectLineSemanticInputOutput(t *testing.T) {
	term := govt.New(govt.Options{Cols: 20, Rows: 5})
	term.SemanticPrompt(govt.SemanticEndPromptStartInput)
	term.WriteString("hello")
	term.SemanticPrompt(govt.SemanticEndInputStartOutput)
	term.WriteString("world")
	in := SelectLineBoundary(term, Point{Row: 0, Col: 1})
	if in == nil || in.TextTrim(term, false) != "hello" {
		t.Fatalf("input = %v", in)
	}
	out := SelectLineBoundary(term, Point{Row: 0, Col: 7})
	if out == nil || out.TextTrim(term, false) != "world" {
		t.Fatalf("output = %v", out)
	}
}

func TestGhosttyScreenSelectLineSemanticUnwritten(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 1})
	term.SemanticPrompt(govt.SemanticFreshLineNewPrompt)
	term.WriteString("x\x1b[2Cm")
	if got := SelectLineBoundary(term, Point{Row: 0, Col: 1}); got != nil {
		t.Fatalf("col1 = %v", got)
	}
	if got := SelectLineBoundary(term, Point{Row: 0, Col: 2}); got != nil {
		t.Fatalf("col2 = %v", got)
	}
	if got := SelectLineBoundary(term, Point{Row: 0, Col: 0}); got == nil || got.TextTrim(term, false) != "x" {
		t.Fatalf("x = %v", got)
	}
	if got := SelectLineBoundary(term, Point{Row: 0, Col: 3}); got == nil || got.TextTrim(term, false) != "m" {
		t.Fatalf("m = %v", got)
	}
}

func TestGhosttyScreenSelectLineSemanticMidRow(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 5})
	term.SemanticPrompt(govt.SemanticEndInputStartOutput)
	term.WriteString("out")
	term.SemanticPrompt(govt.SemanticFreshLineNewPrompt)
	term.WriteString("$>")
	term.SemanticPrompt(govt.SemanticEndPromptStartInput)
	term.WriteString("cmd")
	cases := []struct {
		col  int
		want string
	}{{1, "out"}, {3, "$>"}, {6, "cmd"}}
	for _, tc := range cases {
		sel := SelectLineBoundary(term, Point{Row: 0, Col: tc.col})
		if sel == nil || sel.TextTrim(term, false) != tc.want {
			t.Fatalf("col %d = %v", tc.col, sel)
		}
	}
}

func TestGhosttyScreenSelectLineSemanticSoftWrap(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 5})
	term.SemanticPrompt(govt.SemanticFreshLineNewPrompt)
	term.WriteString("$ ")
	term.SemanticPrompt(govt.SemanticEndPromptStartInput)
	term.WriteString("cmd12")
	term.SemanticPrompt(govt.SemanticEndInputStartOutput)
	term.WriteString("out")
	for _, p := range []Point{{0, 3}, {1, 0}} {
		sel := SelectLineBoundary(term, p)
		if sel == nil || sel.TextTrim(term, false) != "cmd12" {
			t.Fatalf("input %+v = %v", p, sel)
		}
	}
	sel := SelectLineBoundary(term, Point{Row: 1, Col: 3})
	if sel == nil || sel.TextTrim(term, false) != "out" {
		t.Fatalf("output = %v", sel)
	}
}

func TestGhosttyScreenSelectLineSemanticFirstCell(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 5})
	term.SemanticPrompt(govt.SemanticEndPromptStartInput)
	term.WriteString("12345")
	term.SemanticPrompt(govt.SemanticEndInputStartOutput)
	term.WriteString("ABCDE")
	in := SelectLineBoundary(term, Point{Row: 0, Col: 2})
	if in == nil || in.TextTrim(term, false) != "12345" {
		t.Fatalf("input = %v", in)
	}
	out := SelectLineBoundary(term, Point{Row: 1, Col: 2})
	if out == nil || out.TextTrim(term, false) != "ABCDE" {
		t.Fatalf("output = %v", out)
	}
}
