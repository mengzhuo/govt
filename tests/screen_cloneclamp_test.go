package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenCloneClamp(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	clone := term.CloneRows(-5, 100)
	if cols, rows := clone.Size(); cols != 5 || rows != 3 {
		t.Fatalf("size = %dx%d", cols, rows)
	}
	if got := viewportText(clone); got != "1\n2\n3" {
		t.Fatalf("text = %q", got)
	}
}

func TestScreenCloneInverted(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	clone := term.CloneRows(2, 1)
	if _, rows := clone.Size(); rows != 1 {
		t.Fatalf("rows = %d", rows)
	}
	if got := viewportText(clone); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestScreenCloneStyle(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[1;4mA\x1b[0m")
	clone := term.CloneRows(0, 0)
	src := term.Cell(0, 0).Style
	dst := clone.Cell(0, 0).Style
	if src != dst {
		t.Fatalf("style = %+v want %+v", dst, src)
	}
}
