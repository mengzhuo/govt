package govt_test

import "strconv"

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalSkinToneWidths(t *testing.T) {
	bases := []rune{0x261D, 0x26F9, 0x270C, 0x270D, 0x1F3CB, 0x1F3CC, 0x1F574, 0x1F575, 0x1F590}
	seconds := []rune{0xFE0F, 0x1F3FB, 0x1F3FC, 0x1F3FD, 0x1F3FE, 0x1F3FF}
	for _, x := range []int{0, 1} {
		for _, base := range bases {
			for _, second := range seconds {
				term := New(Options{Cols: 3, Rows: 5})
				term.WriteString("\x1b[?2027h\x1b[1;" + strconv.Itoa(x+1) + "H")
				term.WriteString(string(base))
				term.WriteString(string(second))
				if c := term.Cursor(); c.X != 2 || c.Y != 0 || (x == 1 && !c.PendingWrap) {
					t.Fatalf("base=%U second=%U x=%d cursor=%+v", base, second, x, c)
				}
				c := term.Cell(x, 0)
				if c.Rune != base || !c.Wide {
					t.Fatalf("base=%U second=%U x=%d cell=%+v", base, second, x, c)
				}
				if !term.Cell(x+1, 0).Cont {
					t.Fatalf("base=%U second=%U tail=%+v", base, second, term.Cell(x+1, 0))
				}
			}
		}
	}
}

func TestTerminalSkinToneLastColumn(t *testing.T) {
	bases := []rune{0x261D, 0x26F9, 0x270C, 0x270D, 0x1F3CB, 0x1F3CC, 0x1F574, 0x1F575, 0x1F590}
	seconds := []rune{0xFE0F, 0x1F3FB, 0x1F3FC, 0x1F3FD, 0x1F3FE, 0x1F3FF}
	for _, base := range bases {
		for _, second := range seconds {
			term := New(Options{Cols: 3, Rows: 5})
			term.WriteString("\x1b[?2027h\x1b[1;3H")
			term.WriteString(string(base))
			term.WriteString(string(second))
			if c := term.Cursor(); c.X != 2 || c.Y != 1 || c.PendingWrap {
				t.Fatalf("base=%U second=%U cursor=%+v", base, second, c)
			}
			if c := term.Cell(0, 1); c.Rune != base || !c.Wide {
				t.Fatalf("base=%U second=%U cell=%+v", base, second, c)
			}
			if !term.Cell(1, 1).Cont {
				t.Fatalf("base=%U second=%U tail=%+v", base, second, term.Cell(1, 1))
			}
			if !term.Cell(2, 0).Cont {
				t.Fatalf("base=%U second=%U spacer=%+v", base, second, term.Cell(2, 0))
			}
		}
	}
}

func TestTerminalSkinToneNoWrap(t *testing.T) {

	bases := []rune{0x261D, 0x26F9, 0x270C, 0x270D, 0x1F3CB, 0x1F3CC, 0x1F574, 0x1F575, 0x1F590}
	seconds := []rune{0xFE0F, 0x1F3FB, 0x1F3FC, 0x1F3FD, 0x1F3FE, 0x1F3FF}
	for _, base := range bases {
		for _, second := range seconds {
			term := New(Options{Cols: 3, Rows: 5})
			term.WriteString("\x1b[?2027h\x1b[?7l\x1b[1;3H")
			term.WriteString(string(base))
			term.WriteString(string(second))
			if c := term.Cursor(); c.X != 2 || c.Y != 0 || !c.PendingWrap {
				t.Fatalf("base=%U second=%U cursor=%+v", base, second, c)
			}
			c := term.Cell(2, 0)
			if c.Rune != base || c.Wide || c.CombiningLen() != 0 {
				t.Fatalf("base=%U second=%U cell=%+v", base, second, c)
			}
		}
	}
}
