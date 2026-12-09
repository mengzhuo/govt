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

func TestGhosttySetGetEventPhysical(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("ctrl+quote=new_window"); err != nil {
		t.Fatal(err)
	}
	b := s.GetEvent(Event{Physical: "key_quote", Mods: ModCtrl})
	if b == nil || b.Action.Name != "new_window" {
		t.Fatalf("physical = %+v", b)
	}
	if b := s.GetEvent(Event{Physical: "key_a", Unicode: 39, Mods: ModCtrl}); b != nil {
		t.Fatalf("physical mismatch = %+v", b)
	}
}

func TestGhosttySetGetEventCodepoint(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("ctrl+'=new_window"); err != nil {
		t.Fatal(err)
	}
	if b := s.GetEvent(Event{Unicode: 39, Mods: ModCtrl}); b == nil {
		t.Fatal("codepoint")
	}
	if b := s.GetEvent(Event{UTF8: "'", Mods: ModCtrl}); b == nil {
		t.Fatal("utf8")
	}
	if b := s.GetEvent(Event{Physical: "key_a", Mods: ModCtrl}); b != nil {
		t.Fatal("physical matched")
	}
}

func TestGhosttySetGetEventFold(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("ctrl+A=new_window"); err != nil {
		t.Fatal(err)
	}
	if b := s.GetEvent(Event{Unicode: 'a', Mods: ModCtrl}); b == nil {
		t.Fatal("lower")
	}
	if b := s.GetEvent(Event{Unicode: 'A', Mods: ModCtrl}); b == nil {
		t.Fatal("upper")
	}
}

func TestGhosttySetGetEventCatchAll(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("catch_all=ignore"); err != nil {
		t.Fatal(err)
	}
	if b := s.GetEvent(Event{Physical: "key_a"}); b == nil || b.Action.Name != "ignore" {
		t.Fatal("catch")
	}
	if b := s.GetEvent(Event{Physical: "key_a", Mods: ModCtrl}); b == nil || b.Action.Name != "ignore" {
		t.Fatal("catch ctrl")
	}
	if err := s.ParseAndPut("ctrl+b=new_window"); err != nil {
		t.Fatal(err)
	}
	if b := s.GetEvent(Event{Physical: "key_b", Unicode: 'b', Mods: ModCtrl}); b == nil || b.Action.Name != "new_window" {
		t.Fatal("specific")
	}
}

func TestGhosttySetGetEventCatchAllMods(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("ctrl+catch_all=close_surface"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("catch_all=ignore"); err != nil {
		t.Fatal(err)
	}
	if b := s.GetEvent(Event{Physical: "key_a", Mods: ModCtrl}); b == nil || b.Action.Name != "close_surface" {
		t.Fatal("ctrl catch")
	}
	if b := s.GetEvent(Event{Physical: "key_a"}); b == nil || b.Action.Name != "ignore" {
		t.Fatal("plain catch")
	}
	if b := s.GetEvent(Event{Physical: "key_a", Mods: ModAlt}); b == nil || b.Action.Name != "ignore" {
		t.Fatal("alt fallback")
	}
}

func TestGhosttyActionFormat(t *testing.T) {
	for _, s := range []string{"text:👻Ghostty'\"", "text:", "set_tab_title:foo bar"} {
		a, err := ParseAction(s)
		if err != nil {
			t.Fatalf("%q: %v", s, err)
		}
		got, err := ParseAction(a.String())
		if err != nil || got.String() != a.String() {
			t.Errorf("roundtrip %q = %+v %v", s, got, err)
		}
	}
	if got := (Action{Name: "set_tab_title", Args: []string{"foo bar"}}).String(); got != "set_tab_title:foo bar" {
		t.Fatalf("title = %q", got)
	}
}

func TestGhosttySetAppendChain(t *testing.T) {
	s := NewSet()
	if err := s.AppendChain(Action{Name: "new_tab"}); err != ErrNoChainParent {
		t.Fatalf("no parent = %v", err)
	}
	s.Put(Trigger{Key: Key{Unicode: 'a'}}, "new_window")
	if err := s.AppendChain(Action{Name: "new_tab"}); err != nil {
		t.Fatal(err)
	}
	b := s.Get(Trigger{Key: Key{Unicode: 'a'}})
	if b == nil || len(b.Chain) != 2 {
		t.Fatalf("chain = %+v", b)
	}
	if _, ok := s.GetTrigger("new_window"); ok {
		t.Fatal("reverse remained")
	}
	if err := s.AppendChain(Action{Name: "close_surface"}); err != nil {
		t.Fatal(err)
	}
	if b := s.Get(Trigger{Key: Key{Unicode: 'a'}}); len(b.Chain) != 3 {
		t.Fatalf("len = %d", len(b.Chain))
	}
	s2 := NewSet()
	s2.PutFlags(Trigger{Key: Key{Unicode: 'a'}}, "new_window", Flags{Consumed: false})
	if err := s2.AppendChain(Action{Name: "new_tab"}); err != nil {
		t.Fatal(err)
	}
	if b := s2.Get(Trigger{Key: Key{Unicode: 'a'}}); b.Flags.Consumed {
		t.Fatal("flags lost")
	}
}

func TestGhosttySetFormatEntriesChain(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a=new_window"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("chain=new_tab"); err != nil {
		t.Fatal(err)
	}
	want := "keybind = a=new_window\nkeybind = chain=new_tab\n"
	if got := s.FormatEntries(); got != want {
		t.Fatalf("format = %q", got)
	}
}

func TestGhosttySetFormatEntriesMultiple(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("ctrl+a=new_window"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("chain=new_tab"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("chain=close_surface"); err != nil {
		t.Fatal(err)
	}
	want := "keybind = ctrl+a=new_window\nkeybind = chain=new_tab\nkeybind = chain=close_surface\n"
	if got := s.FormatEntries(); got != want {
		t.Fatalf("format = %q", got)
	}
}

func TestGhosttySetFormatEntriesText(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a=new_window"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("chain=text:hi"); err != nil {
		t.Fatal(err)
	}
	want := "keybind = a=new_window\nkeybind = chain=text:hi\n"
	if got := s.FormatEntries(); got != want {
		t.Fatalf("format = %q", got)
	}
}

func TestGhosttySetCloneChained(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a=new_window"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("chain=new_tab"); err != nil {
		t.Fatal(err)
	}
	c := s.Clone()
	b := c.Get(Trigger{Key: Key{Unicode: 'a'}})
	if b == nil || len(b.Chain) != 2 {
		t.Fatalf("clone chain = %+v", b)
	}
}

func TestGhosttySetChainPerformableReverse(t *testing.T) {
	s := NewSet()
	s.PutFlags(Trigger{Key: Key{Unicode: 'a'}}, "new_window", Flags{Consumed: true, Performable: true})
	if err := s.AppendChain(Action{Name: "new_tab"}); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.GetTrigger("new_window"); ok {
		t.Fatal("performable reverse")
	}
}

func TestGhosttySetChainRestoreReverse(t *testing.T) {
	s := NewSet()
	s.Put(Trigger{Key: Key{Unicode: 'a'}}, "new_window")
	s.Put(Trigger{Key: Key{Unicode: 'b'}}, "new_window")
	if tr, ok := s.GetTrigger("new_window"); !ok || tr.Key.Unicode != 'b' {
		t.Fatal("initial reverse")
	}
	if err := s.AppendChain(Action{Name: "new_tab"}); err != nil {
		t.Fatal(err)
	}
	tr, ok := s.GetTrigger("new_window")
	if !ok || tr.Key.Unicode != 'a' {
		t.Fatalf("restored = %+v %v", tr, ok)
	}
}

func TestGhosttySetCloneChainedText(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a=new_window"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("chain=text:hi"); err != nil {
		t.Fatal(err)
	}
	c := s.Clone()
	b := c.Get(Trigger{Key: Key{Unicode: 'a'}})
	if b == nil || len(b.Chain) != 2 || b.Chain[1].Text != "hi" {
		t.Fatalf("clone text = %+v", b)
	}
}

func TestGhosttySetUnbindLeader(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a>b=new_window"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("a>b=unbind"); err != nil {
		t.Fatal(err)
	}
	if s.GetLeader(Trigger{Key: Key{Unicode: 'a'}}) != nil {
		t.Fatal("leader remains")
	}
}

func TestGhosttySetUnbindLeaderNotSet(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a>b=unbind"); err != nil {
		t.Fatal(err)
	}
	if s.GetLeader(Trigger{Key: Key{Unicode: 'a'}}) != nil {
		t.Fatal("leader exists")
	}
}

func TestGhosttySetSequenceReverse(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("a=new_window"); err != nil {
		t.Fatal(err)
	}
	if err := s.ParseAndPut("ctrl+a>b=new_window"); err != nil {
		t.Fatal(err)
	}
	tr, ok := s.GetTrigger("new_window")
	if !ok || tr.Key.Unicode != 'a' || tr.Mods != 0 {
		t.Fatalf("reverse = %+v %v", tr, ok)
	}
}

func TestGhosttySetPutOverwritesSequence(t *testing.T) {
	s := NewSet()
	if err := s.ParseAndPut("ctrl+a>b=new_window"); err != nil {
		t.Fatal(err)
	}
	s.Put(Trigger{Mods: ModCtrl, Key: Key{Unicode: 'a'}}, "new_window")
	if s.GetLeader(Trigger{Mods: ModCtrl, Key: Key{Unicode: 'a'}}) != nil {
		t.Fatal("leader remains")
	}
	if b := s.Get(Trigger{Mods: ModCtrl, Key: Key{Unicode: 'a'}}); b == nil {
		t.Fatal("leaf missing")
	}
}
