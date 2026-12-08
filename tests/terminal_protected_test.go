package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalProtectedMode(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 3})
	if term.Screen().Cursor().Protected {
		t.Fatal("initially protected")
	}
	term.SetProtectedMode(ProtectedOff)
	if term.Screen().Cursor().Protected {
		t.Fatal("off protected")
	}
	term.SetProtectedMode(ProtectedISO)
	if !term.Screen().Cursor().Protected {
		t.Fatal("iso unprotected")
	}
	term.SetProtectedMode(ProtectedDEC)
	if !term.Screen().Cursor().Protected {
		t.Fatal("dec unprotected")
	}
	term.SetProtectedMode(ProtectedOff)
	if term.Screen().Cursor().Protected {
		t.Fatal("off protected")
	}
}

func TestTerminalProtectedEraseCharsISO(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedISO)
	term.WriteString("ABC\x1b[1;1H\x1b[2X")
	if got := screenText(term, true); got != "ABC" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalProtectedEraseCharsDEC(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedISO)
	term.WriteString("ABC")
	term.SetProtectedMode(ProtectedDEC)
	term.SetProtectedMode(ProtectedOff)
	term.WriteString("\x1b[1;1H\x1b[2X")
	if got := screenText(term, true); got != "  C" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalProtectedEraseLineISO(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedISO)
	term.WriteString("ABCDE\x1b[1;3H\x1b[K")
	if got := screenText(term, true); got != "ABCDE" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalProtectedEraseLineDEC(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedDEC)
	term.WriteString("ABCDE\x1b[1;3H\x1b[K")
	if got := screenText(term, true); got != "AB" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalProtectedEraseLineLeft(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedISO)
	term.WriteString("ABCDE\x1b[1;3H\x1b[1K")
	if got := screenText(term, true); got != "ABCDE" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalProtectedEraseLineComplete(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedISO)
	term.WriteString("ABCDE\x1b[1;3H\x1b[2K")
	if got := screenText(term, true); got != "ABCDE" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalProtectedEraseDisplayBelow(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedISO)
	term.WriteString("ABCDE\r\nFGHIJ\r\nKLMNO\x1b[2;3H\x1b[J")
	if got := screenText(term, true); got != "ABCDE\nFGHIJ\nKLMNO" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalProtectedEraseDisplayAbove(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedISO)
	term.WriteString("ABCDE\r\nFGHIJ\r\nKLMNO\x1b[2;3H\x1b[1J")
	if got := screenText(term, true); got != "ABCDE\nFGHIJ\nKLMNO" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalProtectedSaveCursor(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SetProtectedMode(ProtectedISO)
	term.WriteString("\x1b[1;10H")
	term.Screen().SaveCursorOrigin(false)
	term.SetProtectedMode(ProtectedOff)
	term.Screen().RestoreCursor()
	if !term.Screen().Cursor().Protected {
		t.Fatal("protected not restored")
	}
}

func TestTerminalDECSCA(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1\"qABC\x1b[1;1H\x1b[2X")
	if got := screenText(term, true); got != "ABC" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalProtectedEraseDisplayComplete(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SetProtectedMode(ProtectedISO)
	term.WriteString("ABCDE\r\n123456789")
	term.WriteString("\x1b[2J")
	if got := screenText(term, true); got != "ABCDE\n123456789" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalProtectedEraseDisplayCompleteDEC(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SetProtectedMode(ProtectedDEC)
	term.WriteString("ABCDE\r\n123456789")
	term.WriteString("\x1b[2J")
	if got := screenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalProtectedForce(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedDEC)
	term.WriteString("ABCDE")
	scr := term.Screen()
	scr.SetCursor(0, 0)
	scr.EraseLine(0, scr.EraseStyle(), true)
	if got := screenText(term, true); got != "ABCDE" {
		t.Fatalf("forced = %q", got)
	}
	scr.EraseLine(0, scr.EraseStyle(), false)
	if got := screenText(term, true); got != "" {
		t.Fatalf("normal = %q", got)
	}
}

func TestTerminalProtectedForceDisplay(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedDEC)
	term.WriteString("ABCDE\r\nFGHIJ")
	scr := term.Screen()
	scr.EraseDisplay(2, scr.EraseStyle(), true)
	if got := screenText(term, true); got != "ABCDE\nFGHIJ" {
		t.Fatalf("forced = %q", got)
	}
	scr.EraseDisplay(2, scr.EraseStyle(), false)
	if got := screenText(term, true); got != "" {
		t.Fatalf("normal = %q", got)
	}
}

func TestTerminalProtectedForceBelow(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedDEC)
	term.WriteString("ABCDE\r\nFGHIJ\r\nKLMNO")
	term.WriteString("\x1b[2;3H")
	scr := term.Screen()
	scr.EraseDisplay(0, scr.EraseStyle(), true)
	if got := screenText(term, true); got != "ABCDE\nFGHIJ\nKLMNO" {
		t.Fatalf("below = %q", got)
	}
}

func TestTerminalProtectedForceAbove(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedDEC)
	term.WriteString("ABCDE\r\nFGHIJ\r\nKLMNO")
	term.WriteString("\x1b[2;3H")
	scr := term.Screen()
	scr.EraseDisplay(1, scr.EraseStyle(), true)
	if got := screenText(term, true); got != "ABCDE\nFGHIJ\nKLMNO" {
		t.Fatalf("above = %q", got)
	}
}

func TestTerminalProtectedForceChars(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedDEC)
	term.WriteString("ABCDE")
	term.WriteString("\x1b[1;1H")
	scr := term.Screen()
	scr.EraseChars(3, true)
	if got := screenText(term, true); got != "ABCDE" {
		t.Fatalf("forced = %q", got)
	}
	scr.EraseChars(3, false)
	if got := screenText(term, true); got != "   DE" {
		t.Fatalf("normal = %q", got)
	}
}
