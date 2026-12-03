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

func TestGhosttyOSC52QueryUnknown(t *testing.T) {
	q := 0
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{ClipboardQuery: func(s string) ([]byte, bool) { q++; return []byte("x"), true }}})
	term.WriteString("\x1b]52;x;?\x1b\\")
	if q != 0 {
		t.Fatalf("queries = %d", q)
	}
}

func TestGhosttyOSC52SelectionS(t *testing.T) {
	sel := ""
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Clipboard: func(s string, d []byte) { sel = s }}})
	term.WriteString("\x1b]52;s;QQ==\x1b\\")
	if sel != "s" {
		t.Fatalf("sel = %q", sel)
	}
}

func TestGhosttyOSC52Selection7(t *testing.T) {
	sel := ""
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Clipboard: func(s string, d []byte) { sel = s }}})
	term.WriteString("\x1b]52;7;QQ==\x1b\\")
	if sel != "7" {
		t.Fatalf("sel = %q", sel)
	}
}

func TestGhosttyOSC52DefaultSelector(t *testing.T) {
	sel := ""
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Clipboard: func(s string, d []byte) { sel = s }}})
	term.WriteString("\x1b]52;;QQ==\x1b\\")
	if sel != "c" {
		t.Fatalf("sel = %q", sel)
	}
}

func TestGhosttyOSC52MultiSelector(t *testing.T) {
	n := 0
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Clipboard: func(s string, d []byte) { n++ }}})
	term.WriteString("\x1b]52;cc;QQ==\x1b\\")
	if n != 0 {
		t.Fatalf("calls = %d", n)
	}
}

func TestGhosttyOSC52URLSafe(t *testing.T) {
	n := 0
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Clipboard: func(s string, d []byte) { n++ }}})
	term.WriteString("\x1b]52;c;-_-_\x1b\\")
	if n != 0 {
		t.Fatalf("calls = %d", n)
	}
}

func TestGhosttyOSC52NoPadding(t *testing.T) {
	n := 0
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Clipboard: func(s string, d []byte) { n++ }}})
	term.WriteString("\x1b]52;c;QQ\x1b\\")
	if n != 0 {
		t.Fatalf("calls = %d", n)
	}
}
