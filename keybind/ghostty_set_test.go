package keybind

import "testing"

func TestGhosttySetParseAndPut(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a=new_window"); err != nil {
		t.Fatal(err)
	}
	b := s.Get(Trigger{Key: Key{Unicode: 'a'}})
	if b == nil || b.Action.Name != "new_window" {
		t.Fatalf("forward = %+v", b)
	}
	if tr, ok := s.GetTrigger("new_window"); !ok || tr.Key.Unicode != 'a' {
		t.Fatalf("reverse = %+v %v", tr, ok)
	}
	if s.ChainParent() == nil || s.ChainParent().Key.Unicode != 'a' {
		t.Fatal("chain parent")
	}
	s = NewSet()
	if err := s.ParseAndPut("unconsumed:a=new_window"); err != nil {
		t.Fatal(err)
	}
	b = s.Get(Trigger{Key: Key{Unicode: 'a'}})
	if b == nil || b.Flags.Consumed {
		t.Fatalf("unconsumed = %+v", b)
	}
	s = NewSet()
	if err := s.ParseAndPut("a=new_window"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("a=unbind"); err != nil {
		t.Fatal(err)
	}
	if s.Get(Trigger{Key: Key{Unicode: 'a'}}) != nil {
		t.Fatal("unbind left binding")
	}
	if _, ok := s.GetTrigger("new_window"); ok {
		t.Fatal("unbind left reverse")
	}
	if s.ChainParent() != nil {
		t.Fatal("unbind left chain parent")
	}
}
