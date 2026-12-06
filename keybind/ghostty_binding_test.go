package keybind

import "testing"

func TestGhosttyParseTriggers(t *testing.T) {
	cases := []struct {
		in    string
		mods  Mods
		key   Key
		flags Flags
	}{
		{"a=ignore", 0, Key{Unicode: 'a'}, Flags{Consumed: true}},
		{"shift+a=ignore", ModShift, Key{Unicode: 'a'}, Flags{Consumed: true}},
		{"ctrl+a=ignore", ModCtrl, Key{Unicode: 'a'}, Flags{Consumed: true}},
		{"shift+ctrl+a=ignore", ModShift | ModCtrl, Key{Unicode: 'a'}, Flags{Consumed: true}},
		{"a+shift=ignore", ModShift, Key{Unicode: 'a'}, Flags{Consumed: true}},
		{"shift+key_a=ignore", ModShift, Key{Physical: "key_a"}, Flags{Consumed: true}},
		{"shift+ö=ignore", ModShift, Key{Unicode: 'ö'}, Flags{Consumed: true}},
		{"unconsumed:shift+a=ignore", ModShift, Key{Unicode: 'a'}, Flags{Consumed: false}},
		{"unconsumed:key_a+shift=ignore", ModShift, Key{Physical: "key_a"}, Flags{Consumed: false}},
		{"performable:shift+a=ignore", ModShift, Key{Unicode: 'a'}, Flags{Consumed: true, Performable: true}},
	}
	for _, tc := range cases {
		b, err := ParseSingle(tc.in)
		if err != nil {
			t.Fatalf("%q: %v", tc.in, err)
		}
		if b.Trigger.Mods != tc.mods || b.Trigger.Key != tc.key || b.Flags != tc.flags {
			t.Errorf("%q = %+v", tc.in, b)
		}
	}
	for _, bad := range []string{"foo=ignore", "shift+shift+a=ignore", "a+b=ignore"} {
		if _, err := ParseSingle(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestGhosttyParseW3C(t *testing.T) {
	b, err := ParseSingle("KeyA=ignore")
	if err != nil || b.Trigger.Key.Physical != "key_a" {
		t.Fatalf("KeyA = %+v %v", b, err)
	}
	if _, err := ParseSingle("Keya=ignore"); err == nil {
		t.Fatal("Keya accepted")
	}
}

func TestGhosttyParseCatchAll(t *testing.T) {
	b, err := ParseSingle("catch_all=ignore")
	if err != nil || !b.Trigger.Key.CatchAll {
		t.Fatalf("catch = %+v %v", b, err)
	}
	b, err = ParseSingle("ctrl+catch_all=ignore")
	if err != nil || !b.Trigger.Key.CatchAll || b.Trigger.Mods != ModCtrl {
		t.Fatalf("ctrl catch = %+v %v", b, err)
	}
}

func TestGhosttyParsePlusSign(t *testing.T) {
	b, err := ParseSingle("+=ignore")
	if err != nil || b.Trigger.Key.Unicode != '+' {
		t.Fatalf("plus = %+v %v", b, err)
	}
	b, err = ParseSingle("ctrl++=ignore")
	if err != nil || b.Trigger.Key.Unicode != '+' || b.Trigger.Mods != ModCtrl {
		t.Fatalf("ctrl plus = %+v %v", b, err)
	}
	if _, err := ParseSingle("++=ignore"); err == nil {
		t.Fatal("++ accepted")
	}
}

func TestGhosttyParseEqualsSign(t *testing.T) {
	b, err := ParseSingle("==ignore")
	if err != nil || b.Trigger.Key.Unicode != '=' {
		t.Fatalf("equals = %+v %v", b, err)
	}
	b, err = ParseSingle("ctrl+==ignore")
	if err != nil || b.Trigger.Key.Unicode != '=' || b.Trigger.Mods != ModCtrl {
		t.Fatalf("ctrl equals = %+v %v", b, err)
	}
	if _, err := ParseSingle("=ignore"); err == nil {
		t.Fatal("= accepted")
	}
}

func TestGhosttyParseTextActionEquals(t *testing.T) {
	cases := []struct{ in, text string }{
		{"==text:=", "="},
		{"==text:=hello", "=hello"},
		{"ctrl+==text:=hello", "=hello"},
		{"=+ctrl=text:=hello", "=hello"},
	}
	for _, tc := range cases {
		b, err := ParseSingle(tc.in)
		if err != nil {
			t.Fatalf("%q: %v", tc.in, err)
		}
		if b.Trigger.Key.Unicode != '=' || b.Action.Text != tc.text {
			t.Errorf("%q = %+v", tc.in, b)
		}
	}
}

func TestGhosttyParseGlobalAll(t *testing.T) {
	b, err := ParseSingle("global:shift+a=ignore")
	if err != nil || !b.Flags.Global || b.Trigger.Mods != ModShift {
		t.Fatalf("global = %+v %v", b, err)
	}
	b, err = ParseSingle("all:key_a+shift=ignore")
	if err != nil || !b.Flags.All || b.Trigger.Key.Physical != "key_a" {
		t.Fatalf("all = %+v %v", b, err)
	}
	b, err = ParseSingle("unconsumed:global:a+shift=ignore")
	if err != nil || !b.Flags.Global || b.Flags.Consumed {
		t.Fatalf("unconsumed global = %+v %v", b, err)
	}
	if _, err := ParseSingle("global:a>b=ignore"); err == nil {
		t.Fatal("global sequence accepted")
	}
}
