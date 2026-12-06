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

func TestGhosttySetPut(t *testing.T) {
	s := NewSet()
	s.Put(Trigger{Key: Key{Unicode: 'a'}}, "new_window")
	if s.ChainParent() == nil || s.ChainParent().Key.Unicode != 'a' {
		t.Fatal("put chain parent")
	}
	if b := s.Get(Trigger{Key: Key{Unicode: 'a'}}); b == nil || !b.Flags.Consumed {
		t.Fatalf("put = %+v", b)
	}
	s = NewSet()
	s.PutFlags(Trigger{Key: Key{Unicode: 'a'}}, "new_window", Flags{Consumed: false})
	if b := s.Get(Trigger{Key: Key{Unicode: 'a'}}); b == nil || b.Flags.Consumed {
		t.Fatalf("put flags = %+v", b)
	}
}

func TestGhosttySetSequenceChainParent(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a>b=new_window"); err != nil {
		t.Fatal(err)
	}
	if s.ChainParent() == nil || s.ChainParent().Key.Unicode != 'b' {
		t.Fatalf("chain parent = %+v", s.ChainParent())
	}
	if err := s.ParseAndPut("a>c=new_tab"); err != nil {
		t.Fatal(err)
	}
	if s.ChainParent() == nil || s.ChainParent().Key.Unicode != 'c' {
		t.Fatalf("second chain parent = %+v", s.ChainParent())
	}
}

func TestGhosttySetSequenceUnbind(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a>b=new_window"); err != nil {
		t.Fatal(err)
	}
	if s.ChainParent() == nil {
		t.Fatal("no chain parent")
	}
	if err := s.ParseAndPut("a>b=unbind"); err != nil {
		t.Fatal(err)
	}
	if s.ChainParent() != nil {
		t.Fatal("unbind left chain parent")
	}
}

func TestGhosttySetSequenceRemaining(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a>b=new_window"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("a>c=new_tab"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("a>b=unbind"); err != nil {
		t.Fatal(err)
	}
	if s.ChainParent() != nil {
		t.Fatal("unbind left chain parent")
	}
	inner := s.GetLeader(Trigger{Key: Key{Unicode: 'a'}})
	if inner == nil || inner.Get(Trigger{Key: Key{Unicode: 'c'}}) == nil {
		t.Fatal("remaining leaf missing")
	}
}

func TestGhosttySetRemove(t *testing.T) {
	s := NewSet()
	s.Put(Trigger{Key: Key{Unicode: 'a'}}, "new_window")
	s.Remove(Trigger{Key: Key{Unicode: 'a'}})
	if s.ChainParent() != nil || s.Get(Trigger{Key: Key{Unicode: 'a'}}) != nil {
		t.Fatal("remove failed")
	}
}

func TestGhosttySetInvalidPreservesChain(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a=new_window"); err != nil {
		t.Fatal(err)
	}
	before := s.ChainParent()
	if err := s.ParseAndPut("a=invalid_action_xyz"); err == nil {
		t.Fatal("invalid accepted")
	}
	if s.ChainParent() == nil || *s.ChainParent() != *before {
		t.Fatal("chain parent changed")
	}
}

func TestGhosttySetClone(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a=new_window"); err != nil {
		t.Fatal(err)
	}
	c := s.Clone()
	if c.ChainParent() != nil {
		t.Fatal("clone chain parent")
	}
	if b := c.Get(Trigger{Key: Key{Unicode: 'a'}}); b == nil || b.Action.Name != "new_window" {
		t.Fatalf("clone leaf = %+v", b)
	}
	if tr, ok := c.GetTrigger("new_window"); !ok || tr.Key.Unicode != 'a' {
		t.Fatal("clone reverse")
	}
}

func TestGhosttySetCloneSequence(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a>b=new_window"); err != nil {
		t.Fatal(err)
	}
	c := s.Clone()
	inner := c.GetLeader(Trigger{Key: Key{Unicode: 'a'}})
	if inner == nil || inner.Get(Trigger{Key: Key{Unicode: 'b'}}) == nil {
		t.Fatal("clone sequence")
	}
}

func TestGhosttySetReverseMapping(t *testing.T) {
	s := NewSet()
	s.Put(Trigger{Key: Key{Unicode: 'a'}}, "new_window")
	s.Put(Trigger{Key: Key{Unicode: 'b'}}, "new_tab")
	if tr, ok := s.GetTrigger("new_window"); !ok || tr.Key.Unicode != 'a' {
		t.Fatal("reverse a")
	}
	if tr, ok := s.GetTrigger("new_tab"); !ok || tr.Key.Unicode != 'b' {
		t.Fatal("reverse b")
	}
}

func TestGhosttySetPerformableReverse(t *testing.T) {
	s := NewSet()
	s.PutFlags(Trigger{Key: Key{Unicode: 'a'}}, "new_window", Flags{Consumed: true, Performable: true})
	if _, ok := s.GetTrigger("new_window"); ok {
		t.Fatal("performable in reverse")
	}
}

func TestGhosttySetOverwriteReverse(t *testing.T) {
	s := NewSet()
	s.Put(Trigger{Key: Key{Unicode: 'a'}}, "new_window")
	s.Put(Trigger{Key: Key{Unicode: 'a'}}, "new_tab")
	if _, ok := s.GetTrigger("new_window"); ok {
		t.Fatal("old reverse remains")
	}
	if tr, ok := s.GetTrigger("new_tab"); !ok || tr.Key.Unicode != 'a' {
		t.Fatal("new reverse missing")
	}
}

func TestGhosttySetOverwriteSequence(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a>b=new_window"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("a=new_tab"); err != nil {
		t.Fatal(err)
	}
	b := s.Get(Trigger{Key: Key{Unicode: 'a'}})
	if b == nil || b.Action.Name != "new_tab" {
		t.Fatalf("overwrite leaf = %+v", b)
	}
	if s.GetLeader(Trigger{Key: Key{Unicode: 'a'}}) != nil {
		t.Fatal("leader remains")
	}
}

func TestGhosttySetOverwriteLeader(t *testing.T) {
	s := NewSet()
	s.Put(Trigger{Key: Key{Unicode: 'a'}}, "new_window")
	if err := s.ParseAndPut("a>b=new_tab"); err != nil {
		t.Fatal(err)
	}
	if s.Get(Trigger{Key: Key{Unicode: 'a'}}) != nil {
		t.Fatal("leaf remains")
	}
	inner := s.GetLeader(Trigger{Key: Key{Unicode: 'a'}})
	if inner == nil || inner.Get(Trigger{Key: Key{Unicode: 'b'}}) == nil {
		t.Fatal("leader missing")
	}
}

func TestGhosttySetChain(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a=new_window"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("chain=new_tab"); err != nil {
		t.Fatal(err)
	}
	b := s.Get(Trigger{Key: Key{Unicode: 'a'}})
	if b == nil || len(b.Chain) != 2 || b.Chain[0].Name != "new_window" || b.Chain[1].Name != "new_tab" {
		t.Fatalf("chain = %+v", b)
	}
	if _, ok := s.GetTrigger("new_window"); ok {
		t.Fatal("chain reverse exists")
	}
}

func TestGhosttySetChainNoParent(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("chain=new_tab"); err == nil {
		t.Fatal("chain without parent accepted")
	}
}

func TestGhosttySetChainMultiple(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a=new_window"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("chain=new_tab"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("chain=close_surface"); err != nil {
		t.Fatal(err)
	}
	if b := s.Get(Trigger{Key: Key{Unicode: 'a'}}); len(b.Chain) != 3 {
		t.Fatalf("chain len = %d", len(b.Chain))
	}
}

func TestGhosttySetChainFlags(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("unconsumed:a=new_window"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("chain=new_tab"); err != nil {
		t.Fatal(err)
	}
	b := s.Get(Trigger{Key: Key{Unicode: 'a'}})
	if b == nil || b.Flags.Consumed || len(b.Chain) != 2 {
		t.Fatalf("chain flags = %+v", b)
	}
}

func TestGhosttySetChainAfterUnbind(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a=new_window"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("a=unbind"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("chain=new_tab"); err == nil {
		t.Fatal("chain after unbind accepted")
	}
}

func TestGhosttySetChainOnSequence(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a>b=new_window"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("chain=new_tab"); err != nil {
		t.Fatal(err)
	}
	inner := s.GetLeader(Trigger{Key: Key{Unicode: 'a'}})
	b := inner.Get(Trigger{Key: Key{Unicode: 'b'}})
	if b == nil || len(b.Chain) != 2 || b.Chain[0].Name != "new_window" || b.Chain[1].Name != "new_tab" {
		t.Fatalf("sequence chain = %+v", b)
	}
}

func TestGhosttySetChainUnbind(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a=new_window"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("chain=unbind"); err == nil {
		t.Fatal("chain unbind accepted")
	}
	if b := s.Get(Trigger{Key: Key{Unicode: 'a'}}); b == nil || b.Action.Name != "new_window" {
		t.Fatalf("original lost = %+v", b)
	}
}
