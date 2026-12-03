package govt

import "testing"

func TestGhosttyTerminalRowStyled(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1mA\x1b[0mB")
	if !term.HistoryRow(0).Styled {
		t.Fatal("row not marked styled")
	}
	term = New(Options{Cols: 5, Rows: 5})
	term.WriteString("AB")
	if term.HistoryRow(0).Styled {
		t.Fatal("plain row marked styled")
	}
}
