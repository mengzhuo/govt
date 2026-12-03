package govt

import "testing"

func FuzzTerminal(f *testing.F) {
	f.Add([]byte("hello world"))
	f.Add([]byte("\x1b[1;31mred\x1b[0m\r\nsecond line"))
	f.Add([]byte("\x1b[?1049halt\x1b[?1049l"))
	f.Add([]byte("\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\"))
	f.Add([]byte("\x1b[38:2::240:143:104mwide 你 e\u0301"))
	f.Add([]byte{0xff, 0x00, 0x9b, 0x31, 0x6d, 0x1b, 0x5b, 0x48})
	f.Add([]byte("\x1bP$qm\x1b\\"))
	f.Fuzz(func(t *testing.T, data []byte) {
		term := New(Options{Cols: 24, Rows: 6, MaxScrollback: 8})
		_, _ = term.Write(data)
		term.Resize(12, 4)
		_ = term.PlainText()
		_ = term.TakeResponses()
		for x := 0; x < 12; x++ {
			_ = term.Cell(x, 0)
		}
		_ = term.Cursor()
	})
}
