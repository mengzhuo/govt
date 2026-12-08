package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalScrollColumnsHyperlink(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC123\r\n")
	term.WriteString("\x1b]8;;http://example.com\x1b\\DEF456\x1b]8;;\x1b\\")
	term.WriteString("\r\nGHI789")
	term.WriteString("\x1b[?69h\x1b[2;4s\x1b[2;2H\x1b[S")
	if got := screenText(term, true); got != "AEF423\nDHI756\nG   89" {
		t.Fatalf("text = %q", got)
	}
	for x := 1; x <= 3; x++ {
		if term.Cell(x, 0).Link == 0 {
			t.Fatalf("row0 cell %d link missing", x)
		}
	}
	if term.Cell(0, 0).Link != 0 {
		t.Fatal("row0 col0 linked")
	}
	if term.Cell(0, 1).Link == 0 {
		t.Fatal("row1 col0 link missing")
	}
	for x := 1; x <= 3; x++ {
		if term.Cell(x, 1).Link != 0 {
			t.Fatalf("row1 cell %d linked", x)
		}
	}
}

func TestTerminalScrollClearsHyperlink(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b]8;;http://example.com\x1b\\ABC\x1b]8;;\x1b\\")
	term.WriteString("\r\nDEF\r\nGHI\x1b[2;2H\x1b[S")
	if got := screenText(term, true); got != "DEF\nGHI" {
		t.Fatalf("text = %q", got)
	}
	for x := 0; x < 3; x++ {
		if term.Cell(x, 0).Link != 0 {
			t.Fatalf("cell %d still linked", x)
		}
	}
}
