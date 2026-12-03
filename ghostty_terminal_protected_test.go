package govt

import "testing"

func TestGhosttyTerminalProtectedMode(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 3})
	if term.Screen().cursor.Protected {
		t.Fatal("initially protected")
	}
	term.SetProtectedMode(ProtectedOff)
	if term.Screen().cursor.Protected {
		t.Fatal("off protected")
	}
	term.SetProtectedMode(ProtectedISO)
	if !term.Screen().cursor.Protected {
		t.Fatal("iso unprotected")
	}
	term.SetProtectedMode(ProtectedDEC)
	if !term.Screen().cursor.Protected {
		t.Fatal("dec unprotected")
	}
	term.SetProtectedMode(ProtectedOff)
	if term.Screen().cursor.Protected {
		t.Fatal("off protected")
	}
}

func TestGhosttyTerminalProtectedEraseCharsISO(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedISO)
	term.WriteString("ABC\x1b[1;1H\x1b[2X")
	if got := ghosttyScreenText(term, true); got != "ABC" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalProtectedEraseCharsDEC(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedISO)
	term.WriteString("ABC")
	term.SetProtectedMode(ProtectedDEC)
	term.SetProtectedMode(ProtectedOff)
	term.WriteString("\x1b[1;1H\x1b[2X")
	if got := ghosttyScreenText(term, true); got != "  C" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalProtectedEraseLineISO(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedISO)
	term.WriteString("ABCDE\x1b[1;3H\x1b[K")
	if got := ghosttyScreenText(term, true); got != "ABCDE" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalProtectedEraseLineDEC(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedDEC)
	term.WriteString("ABCDE\x1b[1;3H\x1b[K")
	if got := ghosttyScreenText(term, true); got != "AB" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalProtectedEraseLineLeft(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedISO)
	term.WriteString("ABCDE\x1b[1;3H\x1b[1K")
	if got := ghosttyScreenText(term, true); got != "ABCDE" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalProtectedEraseLineComplete(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedISO)
	term.WriteString("ABCDE\x1b[1;3H\x1b[2K")
	if got := ghosttyScreenText(term, true); got != "ABCDE" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalProtectedEraseDisplayBelow(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedISO)
	term.WriteString("ABCDE\r\nFGHIJ\r\nKLMNO\x1b[2;3H\x1b[J")
	if got := ghosttyScreenText(term, true); got != "ABCDE\nFGHIJ\nKLMNO" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalProtectedEraseDisplayAbove(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedISO)
	term.WriteString("ABCDE\r\nFGHIJ\r\nKLMNO\x1b[2;3H\x1b[1J")
	if got := ghosttyScreenText(term, true); got != "ABCDE\nFGHIJ\nKLMNO" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalProtectedSaveCursor(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SetProtectedMode(ProtectedISO)
	term.WriteString("\x1b[1;10H")
	term.Screen().saveCursor(false)
	term.SetProtectedMode(ProtectedOff)
	term.Screen().restoreCursor()
	if !term.Screen().cursor.Protected {
		t.Fatal("protected not restored")
	}
}

func TestGhosttyTerminalDECSCA(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1\"qABC\x1b[1;1H\x1b[2X")
	if got := ghosttyScreenText(term, true); got != "ABC" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalProtectedEraseDisplayComplete(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SetProtectedMode(ProtectedISO)
	term.WriteString("ABCDE\r\n123456789")
	term.WriteString("\x1b[2J")
	if got := ghosttyScreenText(term, true); got != "ABCDE\n123456789" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalProtectedEraseDisplayCompleteDEC(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SetProtectedMode(ProtectedDEC)
	term.WriteString("ABCDE\r\n123456789")
	term.WriteString("\x1b[2J")
	if got := ghosttyScreenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalProtectedForce(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedDEC)
	term.WriteString("ABCDE")
	scr := term.Screen()
	scr.setCursor(0, 0)
	scr.EraseLine(0, scr.eraseStyle(), true)
	if got := ghosttyScreenText(term, true); got != "ABCDE" {
		t.Fatalf("forced = %q", got)
	}
	scr.EraseLine(0, scr.eraseStyle(), false)
	if got := ghosttyScreenText(term, true); got != "" {
		t.Fatalf("normal = %q", got)
	}
}

func TestGhosttyTerminalProtectedForceDisplay(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedDEC)
	term.WriteString("ABCDE\r\nFGHIJ")
	scr := term.Screen()
	scr.EraseDisplay(2, scr.eraseStyle(), true)
	if got := ghosttyScreenText(term, true); got != "ABCDE\nFGHIJ" {
		t.Fatalf("forced = %q", got)
	}
	scr.EraseDisplay(2, scr.eraseStyle(), false)
	if got := ghosttyScreenText(term, true); got != "" {
		t.Fatalf("normal = %q", got)
	}
}

func TestGhosttyTerminalProtectedForceBelow(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedDEC)
	term.WriteString("ABCDE\r\nFGHIJ\r\nKLMNO")
	term.WriteString("\x1b[2;3H")
	scr := term.Screen()
	scr.EraseDisplay(0, scr.eraseStyle(), true)
	if got := ghosttyScreenText(term, true); got != "ABCDE\nFGHIJ\nKLMNO" {
		t.Fatalf("below = %q", got)
	}
}

func TestGhosttyTerminalProtectedForceAbove(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedDEC)
	term.WriteString("ABCDE\r\nFGHIJ\r\nKLMNO")
	term.WriteString("\x1b[2;3H")
	scr := term.Screen()
	scr.EraseDisplay(1, scr.eraseStyle(), true)
	if got := ghosttyScreenText(term, true); got != "ABCDE\nFGHIJ\nKLMNO" {
		t.Fatalf("above = %q", got)
	}
}

func TestGhosttyTerminalProtectedForceChars(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.SetProtectedMode(ProtectedDEC)
	term.WriteString("ABCDE")
	term.WriteString("\x1b[1;1H")
	scr := term.Screen()
	scr.EraseChars(3, true)
	if got := ghosttyScreenText(term, true); got != "ABCDE" {
		t.Fatalf("forced = %q", got)
	}
	scr.EraseChars(3, false)
	if got := ghosttyScreenText(term, true); got != "   DE" {
		t.Fatalf("normal = %q", got)
	}
}
