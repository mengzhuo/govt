package govt_test

import "strconv"

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalUniqueStyles(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			term.WriteString("\x1b[" + strconv.Itoa(y+1) + ";" + strconv.Itoa(x+1) + "H")
			term.WriteString("\x1b[48:2::" + strconv.Itoa(x*40) + ":" + strconv.Itoa(y*40) + ":0mX")
			if c := term.Cell(x, y); c.Rune != 'X' || c.Style.BG != RGBColor(uint8(x*40), uint8(y*40), 0) {
				t.Fatalf("cell %d,%d = %+v", x, y, c)
			}
		}
	}
}
