package govt

import "testing"

type printHandler struct {
	BaseHandler
	got []rune
}

func (h *printHandler) Print(r rune) { h.got = append(h.got, r) }

func TestBaseHandlerEmbedding(t *testing.T) {
	h := &printHandler{}
	p := NewParser(h)
	p.WriteString("ok\x1b[1m!")
	if string(h.got) != "ok!" {
		t.Fatalf("got %q", string(h.got))
	}
}
