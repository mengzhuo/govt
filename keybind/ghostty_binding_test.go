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
