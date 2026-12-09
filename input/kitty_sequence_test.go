package input

import "testing"

func TestGhosttyKittySequenceBackspace(t *testing.T) {
	cases := []struct {
		seq  KittySequence
		want string
	}{
		{KittySequence{Key: 127, Final: 'u'}, "\x1b[127u"},
		{KittySequence{Key: 127, Final: 'u', Event: KittyEventRelease}, "\x1b[127;1:3u"},
		{KittySequence{Key: 127, Final: 'u', Mods: ModShift}, "\x1b[127;2u"},
	}
	for _, tc := range cases {
		if got := string(tc.seq.Encode()); got != tc.want {
			t.Errorf("seq = %q want %q", got, tc.want)
		}
	}
}

func TestGhosttyKittySequenceText(t *testing.T) {
	cases := []struct {
		seq  KittySequence
		want string
	}{
		{KittySequence{Key: 127, Final: 'u', Text: "A"}, "\x1b[127;;65u"},
		{KittySequence{Key: 127, Final: 'u', Event: KittyEventRelease, Text: "A"}, "\x1b[127;1:3;65u"},
		{KittySequence{Key: 127, Final: 'u', Mods: ModShift, Text: "A"}, "\x1b[127;2;65u"},
	}
	for _, tc := range cases {
		if got := string(tc.seq.Encode()); got != tc.want {
			t.Errorf("seq = %q want %q", got, tc.want)
		}
	}
}

func TestGhosttyKittySequenceControlText(t *testing.T) {
	if got := string((KittySequence{Key: 127, Final: 'u', Text: "\n"}).Encode()); got != "\x1b[127u" {
		t.Errorf("control = %q", got)
	}
	if got := string((KittySequence{Key: 127, Final: 'u', Text: "A\n"}).Encode()); got != "\x1b[127;;65u" {
		t.Errorf("mixed = %q", got)
	}
}

func TestGhosttyKittySequenceSpecial(t *testing.T) {
	cases := []struct {
		seq  KittySequence
		want string
	}{
		{KittySequence{Key: 1, Final: 'A'}, "\x1b[A"},
		{KittySequence{Key: 1, Final: 'A', Mods: ModShift}, "\x1b[1;2A"},
		{KittySequence{Key: 1, Final: 'A', Mods: ModShift, Event: KittyEventRelease}, "\x1b[1;2:3A"},
	}
	for _, tc := range cases {
		if got := string(tc.seq.Encode()); got != tc.want {
			t.Errorf("seq = %q want %q", got, tc.want)
		}
	}
}
