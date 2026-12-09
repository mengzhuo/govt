package keybind

import "testing"

func TestGhosttyParseChain(t *testing.T) {
	p, err := NewParser("chain=new_tab")
	if err != nil {
		t.Fatal(err)
	}
	e, err := p.Next()
	if err != nil || e == nil || e.Kind != ElemChain || e.Chain.Name != "new_tab" {
		t.Fatalf("chain = %+v %v", e, err)
	}
	if _, err := NewParser("global:chain=ignore"); err == nil {
		t.Fatal("global chain accepted")
	}
	p, err = NewParser("a>chain=ignore")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Next(); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Next(); err == nil {
		t.Fatal("sequence chain accepted")
	}
}

func TestGhosttySequenceIterator(t *testing.T) {
	it := NewSequenceIterator("a")
	if tr, err := it.Next(); err != nil || tr.Key.Unicode != 'a' {
		t.Fatalf("single = %+v %v", tr, err)
	}
	it = NewSequenceIterator("a>b")
	for _, want := range []rune{'a', 'b'} {
		tr, err := it.Next()
		if err != nil || tr.Key.Unicode != want {
			t.Fatalf("multi = %+v %v", tr, err)
		}
	}
	it = NewSequenceIterator("")
	if _, err := it.Next(); err == nil {
		t.Fatal("empty accepted")
	}
	it = NewSequenceIterator(">a")
	if _, err := it.Next(); err == nil {
		t.Fatal("leading empty accepted")
	}
	it = NewSequenceIterator("a>")
	if tr, err := it.Next(); err != nil || tr.Key.Unicode != 'a' {
		t.Fatalf("trailing first = %+v %v", tr, err)
	}
	if _, err := it.Next(); err == nil {
		t.Fatal("trailing empty accepted")
	}
}

func TestGhosttyParseSequences(t *testing.T) {
	p, err := NewParser("ctrl+a=ignore")
	if err != nil {
		t.Fatal(err)
	}
	e, err := p.Next()
	if err != nil || e.Kind != ElemBinding || e.Binding.Trigger.Mods != ModCtrl {
		t.Fatalf("single binding = %+v %v", e, err)
	}
	p, err = NewParser("a>b=ignore")
	if err != nil {
		t.Fatal(err)
	}
	e, err = p.Next()
	if err != nil || e.Kind != ElemLeader || e.Leader.Key.Unicode != 'a' {
		t.Fatalf("leader = %+v %v", e, err)
	}
	e, err = p.Next()
	if err != nil || e.Kind != ElemBinding || e.Binding.Trigger.Key.Unicode != 'b' {
		t.Fatalf("leaf = %+v %v", e, err)
	}
}
