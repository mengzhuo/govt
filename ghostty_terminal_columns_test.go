package govt

import "testing"

func TestGhosttyTerminalInsertColumns(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 3})
	term.WriteString("abcdefg\r\nABCDEFG\r\nzyxwvut")
	scr := term.Screen()
	scr.setCursor(1, 1)
	scr.InsertColumns(2)
	if c := term.Cursor(); c.X != 1 || c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := ghosttyScreenText(term, true); got != "a  bcdef\nA  BCDEF\nz  yxwvu" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertColumnsMargins(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 4})
	term.WriteString("abcdefg\r\nABCDEFG\r\nzyxwvut\r\nZYXWVUT")
	scr := term.Screen()
	scr.setMargins(1, 2)
	scr.setLeftRightMargins(1, 4)
	scr.setCursor(2, 1)
	scr.InsertColumns(1)
	if got := ghosttyScreenText(term, true); got != "abcdefg\nAB CDFG\nzy xwut\nZYXWVUT" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertColumnsOutside(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 4})
	term.WriteString("abcdefg\r\nABCDEFG")
	scr := term.Screen()
	scr.setMargins(2, 3)
	scr.setLeftRightMargins(1, 4)
	scr.setCursor(0, 0)
	scr.InsertColumns(10)
	scr.setCursor(0, 2)
	scr.InsertColumns(10)
	if got := ghosttyScreenText(term, true); got != "abcdefg\nABCDEFG" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalDeleteColumns(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 3})
	term.WriteString("abcdefg\r\nABCDEFG\r\nzyxwvut")
	scr := term.Screen()
	scr.setCursor(1, 1)
	scr.DeleteColumns(2)
	if c := term.Cursor(); c.X != 1 || c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := ghosttyScreenText(term, true); got != "adefg\nADEFG\nzwvut" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalDeleteColumnsMargins(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 4})
	term.WriteString("abcdefg\r\nABCDEFG\r\nzyxwvut\r\nZYXWVUT")
	scr := term.Screen()
	scr.setMargins(1, 2)
	scr.setLeftRightMargins(1, 4)
	scr.setCursor(2, 1)
	scr.DeleteColumns(99)
	if got := ghosttyScreenText(term, true); got != "abcdefg\nAB   FG\nzy   ut\nZYXWVUT" {
		t.Fatalf("text = %q", got)
	}
}
