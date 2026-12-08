package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalResizeSyncOutput(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?2026h")
	term.Resize(10, 5)
	if term.DECMode(2026) {
		t.Fatal("synchronized output not reset")
	}
}
