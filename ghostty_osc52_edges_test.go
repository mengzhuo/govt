package govt

import "testing"

func TestGhosttyOSC52InvalidBase64(t *testing.T) {
	n := 0
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Clipboard: func(s string, d []byte) { n++ }}})
	term.WriteString("\x1b]52;c;%%%\x1b\\")
	if n != 0 {
		t.Fatalf("calls = %d", n)
	}
}

func TestGhosttyOSC52Empty(t *testing.T) {
	var data []byte
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Clipboard: func(s string, d []byte) { data = d }}})
	term.WriteString("\x1b]52;c;\x1b\\")
	if data == nil || len(data) != 0 {
		t.Fatalf("data = %v", data)
	}
}

func TestGhosttyOSC52UnknownSelector(t *testing.T) {
	n := 0
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Clipboard: func(s string, d []byte) { n++ }}})
	term.WriteString("\x1b]52;x;QQ==\x1b\\")
	if n != 0 {
		t.Fatalf("calls = %d", n)
	}
}

func TestGhosttyOSC52Malformed(t *testing.T) {
	n := 0
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Clipboard: func(s string, d []byte) { n++ }}})
	term.WriteString("\x1b]52;c\x1b\\")
	if n != 0 {
		t.Fatalf("calls = %d", n)
	}
}
