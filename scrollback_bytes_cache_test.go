package govt

import "testing"

func checkSBCache(t *testing.T, term *Terminal) {
	t.Helper()
	s := term.Screen()
	total := 0
	for i := 0; i < s.scrollback.Len(); i++ {
		total += len(rowText(s.scrollback.At(i))) + 1
	}
	if s.sbBytes != total {
		t.Fatalf("sbBytes = %d, want %d (rows=%d)", s.sbBytes, total, s.scrollback.Len())
	}
}

func TestScrollbackByteCache(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5, MaxScrollback: 1000})
	term.SetScrollbackMaxBytes(1 << 30)
	for i := 0; i < 40; i++ {
		term.WriteString("hello world\r\n")
	}
	checkSBCache(t, term)

	term.Resize(30, 6)
	checkSBCache(t, term)

	term.SetScrollbackMaxBytes(128)
	checkSBCache(t, term)

	term.ClearHistory()
	checkSBCache(t, term)

	for i := 0; i < 10; i++ {
		term.WriteString("abc\r\n")
	}
	term.SetScrollbackMaxRows(2)
	checkSBCache(t, term)
}
