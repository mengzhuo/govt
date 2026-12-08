package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenPageList(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10, MaxScrollback: 1000})
	for i := 0; i < 100; i++ {
		term.WriteString("x\r\n")
	}
	pages := term.Screen().Pages()
	if len(pages.Pages) < 2 {
		t.Fatalf("pages = %d", len(pages.Pages))
	}
	total := 0
	for _, p := range pages.Pages {
		if p.Rows() <= 0 || p.Cols != 10 {
			t.Fatalf("page = %+v", p)
		}
		total += p.Rows()
	}
	if total < 100 {
		t.Fatalf("rows = %d", total)
	}
}

func TestScreenPagePin(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10, MaxScrollback: 1000})
	term.WriteString("abc")
	pin := term.Screen().PinAt(0, 0)
	if !term.Screen().Valid(pin) {
		t.Fatalf("pin invalid = %+v", pin)
	}
	for i := 0; i < 20; i++ {
		term.WriteString("x\r\n")
	}
	if term.Screen().Valid(pin) {
		t.Fatalf("pin survived scroll = %+v", pin)
	}
}
