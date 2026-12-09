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

func TestGhosttyTriggerEqual(t *testing.T) {
	a := Trigger{Mods: ModCtrl, Key: Key{Physical: "key_arrow_up"}}
	if !a.Equal(a) {
		t.Fatal("same not equal")
	}
	if a.Equal(Trigger{Mods: ModCtrl, Key: Key{Physical: "key_arrow_down"}}) {
		t.Fatal("different key equal")
	}
	if a.Equal(Trigger{Mods: ModShift, Key: Key{Physical: "key_arrow_up"}}) {
		t.Fatal("different mods equal")
	}
	if !(Trigger{Key: Key{Unicode: 'a'}}).Equal(Trigger{Key: Key{Unicode: 'a'}}) {
		t.Fatal("unicode not equal")
	}
	if (Trigger{Key: Key{Unicode: 'a'}}).Equal(Trigger{Key: Key{Physical: "key_a"}}) {
		t.Fatal("types equal")
	}
}

func TestGhosttyParseModifierAliases(t *testing.T) {
	cases := map[string]Mods{
		"cmd+a": ModSuper, "command+a": ModSuper,
		"opt+a": ModAlt, "option+a": ModAlt,
		"control+a": ModCtrl,
	}
	for in, want := range cases {
		b, err := ParseSingle(in + "=ignore")
		if err != nil || b.Trigger.Mods != want {
			t.Errorf("%q = %+v %v", in, b, err)
		}
	}
}

func TestGhosttyParseActionTypes(t *testing.T) {
	if _, err := ParseSingle("a=nopenopenope"); err == nil {
		t.Fatal("invalid action accepted")
	}
	if _, err := ParseSingle("a=ignore:A"); err == nil {
		t.Fatal("ignore param accepted")
	}
	cases := []struct {
		in   string
		name string
		args []string
	}{
		{"a=csi:A", "csi", []string{"A"}},
		{"a=esc:A", "esc", []string{"A"}},
		{"a=set_surface_title:surface", "set_surface_title", []string{"surface"}},
		{"a=new_split:right", "new_split", []string{"right"}},
		{"a=new_split", "new_split", []string{"auto"}},
		{"a=jump_to_prompt:-1", "jump_to_prompt", []string{"-1"}},
		{"a=scroll_page_fractional:-0.5", "scroll_page_fractional", []string{"-0.5"}},
		{"a=resize_split:up,10", "resize_split", []string{"up", "10"}},
	}
	for _, tc := range cases {
		b, err := ParseSingle(tc.in)
		if err != nil || b.Action.Name != tc.name || len(b.Action.Args) != len(tc.args) {
			t.Errorf("%q = %+v %v", tc.in, b.Action, err)
			continue
		}
		for i := range tc.args {
			if b.Action.Args[i] != tc.args[i] {
				t.Errorf("%q args = %v", tc.in, b.Action.Args)
			}
		}
	}
	for _, bad := range []string{"a=resize_split:up", "a=resize_split:up,10,12", "a=resize_split:up,four"} {
		if _, err := ParseSingle(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestGhosttyParseFontClipboard(t *testing.T) {
	cases := []struct{ in, name string }{
		{"a=increase_font_size:1.5", "increase_font_size"},
		{"a=decrease_font_size:2.5", "decrease_font_size"},
		{"a=reset_font_size", "reset_font_size"},
		{"a=set_font_size:13.5", "set_font_size"},
		{"a=copy_to_clipboard", "copy_to_clipboard"},
		{"a=copy_to_clipboard:html", "copy_to_clipboard"},
		{"a=write_screen_file:copy", "write_screen_file"},
		{"a=write_screen_file:copy,html", "write_screen_file"},
	}
	for _, tc := range cases {
		b, err := ParseSingle(tc.in)
		if err != nil || b.Action.Name != tc.name {
			t.Errorf("%q = %+v %v", tc.in, b.Action, err)
		}
	}
	if got := ParseMust(t, "a=write_screen_file:copy,html").Action.String(); got != "write_screen_file:copy,html" {
		t.Fatalf("format = %q", got)
	}
	for _, bad := range []string{"a=write_screen_file:", "a=write_screen_file:,", "a=write_screen_file:copy,bad"} {
		if _, err := ParseSingle(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func ParseMust(t *testing.T, s string) Binding {
	t.Helper()
	b, err := ParseSingle(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestGhosttyParseBackwardsCompat(t *testing.T) {
	b, err := ParseSingle("zero=ignore")
	if err != nil || b.Trigger.Key.Unicode != '0' || b.Trigger.Key.Physical != "" {
		t.Fatalf("zero = %+v %v", b.Trigger.Key, err)
	}
	b, err = ParseSingle("physical:zero=ignore")
	if err != nil || b.Trigger.Key.Physical != "key_0" {
		t.Fatalf("physical zero = %+v %v", b.Trigger.Key, err)
	}
	if _, err := ParseSingle("zero+one=ignore"); err == nil {
		t.Fatal("duplicates accepted")
	}
}

func TestGhosttyActionClone(t *testing.T) {
	a := Action{Name: "text", Text: "hi", Args: []string{"a"}}
	c := a.Clone()
	c.Args[0] = "b"
	if a.Args[0] != "a" || c.Text != "hi" {
		t.Fatalf("clone = %+v", a)
	}
}
