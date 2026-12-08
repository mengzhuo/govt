package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalInsertColumns(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 3})
	term.WriteString("abcdefg\r\nABCDEFG\r\nzyxwvut")
	scr := term.Screen()
	scr.SetCursor(1, 1)
	scr.InsertColumns(2)
	if c := term.Cursor(); c.X != 1 || c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := screenText(term, true); got != "a  bcdef\nA  BCDEF\nz  yxwvu" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertColumnsMargins(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 4})
	term.WriteString("abcdefg\r\nABCDEFG\r\nzyxwvut\r\nZYXWVUT")
	scr := term.Screen()
	scr.SetMargins(1, 2)
	scr.SetScrollMargins(1, 4)
	scr.SetCursor(2, 1)
	scr.InsertColumns(1)
	if got := screenText(term, true); got != "abcdefg\nAB CDFG\nzy xwut\nZYXWVUT" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertColumnsOutside(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 4})
	term.WriteString("abcdefg\r\nABCDEFG")
	scr := term.Screen()
	scr.SetMargins(2, 3)
	scr.SetScrollMargins(1, 4)
	scr.SetCursor(0, 0)
	scr.InsertColumns(10)
	scr.SetCursor(0, 2)
	scr.InsertColumns(10)
	if got := screenText(term, true); got != "abcdefg\nABCDEFG" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalDeleteColumns(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 3})
	term.WriteString("abcdefg\r\nABCDEFG\r\nzyxwvut")
	scr := term.Screen()
	scr.SetCursor(1, 1)
	scr.DeleteColumns(2)
	if c := term.Cursor(); c.X != 1 || c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := screenText(term, true); got != "adefg\nADEFG\nzwvut" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalDeleteColumnsMargins(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 4})
	term.WriteString("abcdefg\r\nABCDEFG\r\nzyxwvut\r\nZYXWVUT")
	scr := term.Screen()
	scr.SetMargins(1, 2)
	scr.SetScrollMargins(1, 4)
	scr.SetCursor(2, 1)
	scr.DeleteColumns(99)
	if got := screenText(term, true); got != "abcdefg\nAB   FG\nzy   ut\nZYXWVUT" {
		t.Fatalf("text = %q", got)
	}
}
