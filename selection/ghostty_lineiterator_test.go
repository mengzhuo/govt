package selection

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func TestGhosttyScreenLineIterator(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 5})
	term.WriteString("1ABCD\r\n2EFGH")
	it := NewLineIterator(term)
	for _, want := range []string{"1ABCD", "2EFGH"} {
		sel := it.Next()
		if sel == nil || sel.TextTrim(term, false) != want {
			t.Fatalf("line = %v want %q", sel, want)
		}
	}
}

func TestGhosttyScreenLineIteratorSoftWrap(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 5})
	term.WriteString("1ABCD2EFGH\r\n3ABCD")
	it := NewLineIterator(term)
	for _, want := range []string{"1ABCD2EFGH", "3ABCD"} {
		sel := it.Next()
		if sel == nil || sel.TextTrim(term, false) != want {
			t.Fatalf("line = %v want %q", sel, want)
		}
	}
}

func TestGhosttyScreenLineIteratorEmpty(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 3})
	if sel := NewLineIterator(term).Next(); sel != nil {
		t.Fatalf("empty = %v", sel)
	}
}

func TestGhosttyScreenLineIteratorEnd(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 5})
	term.WriteString("1ABCD\r\n2EFGH")
	it := NewLineIterator(term)
	if it.Next() == nil || it.Next() == nil {
		t.Fatal("missing lines")
	}
	if it.Next() != nil {
		t.Fatal("iterator did not end")
	}
}

func TestGhosttyScreenLineIteratorBlank(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 5})
	term.WriteString("1ABCD2EFGH\r\n\r\n3ABCD")
	it := NewLineIterator(term)
	if sel := it.Next(); sel == nil || sel.TextTrim(term, false) != "1ABCD2EFGH" {
		t.Fatalf("first = %v", sel)
	}
	if sel := it.Next(); sel == nil || sel.TextTrim(term, false) != "3ABCD" {
		t.Fatalf("second = %v", sel)
	}
}
