package govt

import "testing"

func ghosttySGRStyle(seq string) Style {
	term := New(Options{Cols: 4, Rows: 1})
	term.WriteString("\x1b[" + seq + "m")
	return term.Screen().Pen()
}

func TestGhosttySGRAttributeCompat(t *testing.T) {
	if AttrBold == 0 || UnderlineSingle == UnderlineNone {
		t.Fatal("attribute constants")
	}
}

// Ghostty: "sgr: Parser"
func TestGhosttySGRParser(t *testing.T) {
	if !ghosttySGRStyle("").IsDefault() || !ghosttySGRStyle("0").IsDefault() {
		t.Fatal("empty SGR")
	}
	if got := ghosttySGRStyle("38;2;40;44;52").FG; got != RGBColor(40, 44, 52) {
		t.Fatalf("fg = %v", got)
	}
	if got := ghosttySGRStyle("38;2;44;52").FG; !got.IsDefault() {
		t.Fatalf("short fg = %v", got)
	}
	if got := ghosttySGRStyle("48;2;40;44;52").BG; got != RGBColor(40, 44, 52) {
		t.Fatalf("bg = %v", got)
	}
	if got := ghosttySGRStyle("48;2;44;52").BG; !got.IsDefault() {
		t.Fatalf("short bg = %v", got)
	}
}

func TestGhosttySGRParserMultiple(t *testing.T) {
	if got := ghosttySGRStyle("0;38;2;40;44;52").FG; got != RGBColor(40, 44, 52) {
		t.Fatalf("fg = %v", got)
	}
}

func TestGhosttySGRUnsupportedColon(t *testing.T) {
	st := ghosttySGRStyle("0:4;1")
	if !st.Has(AttrBold) || st.Underline() != UnderlineNone {
		t.Fatalf("style = %+v", st)
	}
	st = ghosttySGRStyle("0:4:2;1")
	if !st.Has(AttrBold) || st.Underline() != UnderlineNone {
		t.Fatalf("style = %+v", st)
	}
}

func TestGhosttySGRBoldItalicUnderline(t *testing.T) {
	if !ghosttySGRStyle("1").Has(AttrBold) || ghosttySGRStyle("22").Has(AttrBold) {
		t.Fatal("bold")
	}
	if !ghosttySGRStyle("3").Has(AttrItalic) || ghosttySGRStyle("23").Has(AttrItalic) {
		t.Fatal("italic")
	}
	if ghosttySGRStyle("4").Underline() != UnderlineSingle || ghosttySGRStyle("24").Underline() != UnderlineNone {
		t.Fatal("underline")
	}
}

func TestGhosttySGRUnderlineStyles(t *testing.T) {
	cases := []struct {
		seq  string
		want UnderlineStyle
	}{
		{"4:0", UnderlineNone},
		{"4:1", UnderlineSingle},
		{"4:2", UnderlineDouble},
		{"4:3", UnderlineCurly},
		{"4:4", UnderlineDotted},
		{"4:5", UnderlineDashed},
		{"4:9", UnderlineSingle},
	}
	for _, tc := range cases {
		if got := ghosttySGRStyle(tc.seq).Underline(); got != tc.want {
			t.Errorf("%s = %v, want %v", tc.seq, got, tc.want)
		}
	}
}

func TestGhosttySGRUnderlineStyleWithMore(t *testing.T) {
	st := ghosttySGRStyle("4:2;1")
	if st.Underline() != UnderlineDouble || !st.Has(AttrBold) {
		t.Fatalf("style = %+v", st)
	}
}

func TestGhosttySGRUnderlineStyleTooManyColons(t *testing.T) {
	st := ghosttySGRStyle("4:2:3;1")
	if st.Underline() != UnderlineNone || !st.Has(AttrBold) {
		t.Fatalf("style = %+v", st)
	}
}

func TestGhosttySGRBlinkInverseStrike(t *testing.T) {
	if !ghosttySGRStyle("5").Has(AttrBlink) || !ghosttySGRStyle("6").Has(AttrBlink) {
		t.Fatal("blink")
	}
	if ghosttySGRStyle("25").Has(AttrBlink) {
		t.Fatal("reset blink")
	}
	if !ghosttySGRStyle("7").Has(AttrReverse) || ghosttySGRStyle("27").Has(AttrReverse) {
		t.Fatal("inverse")
	}
	if !ghosttySGRStyle("9").Has(AttrStrike) || ghosttySGRStyle("29").Has(AttrStrike) {
		t.Fatal("strike")
	}
}

func TestGhosttySGR8Color(t *testing.T) {
	if got := ghosttySGRStyle("31").FG; got != PaletteColor(1) {
		t.Fatalf("fg = %v", got)
	}
	if got := ghosttySGRStyle("43").BG; got != PaletteColor(3) {
		t.Fatalf("bg = %v", got)
	}
	if got := ghosttySGRStyle("90").FG; got != PaletteColor(8) {
		t.Fatalf("bright fg = %v", got)
	}
	if got := ghosttySGRStyle("103").BG; got != PaletteColor(11) {
		t.Fatalf("bright bg = %v", got)
	}
}

func TestGhosttySGR256Color(t *testing.T) {
	if got := ghosttySGRStyle("38;5;161").FG; got != PaletteColor(161) {
		t.Fatalf("fg = %v", got)
	}
	if got := ghosttySGRStyle("48;5;236").BG; got != PaletteColor(236) {
		t.Fatalf("bg = %v", got)
	}
	if got := ghosttySGRStyle("58;5;9").UnderlineColor; got != PaletteColor(9) {
		t.Fatalf("underline = %v", got)
	}
}

func TestGhosttySGRDirectColors(t *testing.T) {
	if got := ghosttySGRStyle("48:2:1:2:3").BG; got != RGBColor(1, 2, 3) {
		t.Fatalf("bg = %v", got)
	}
	if got := ghosttySGRStyle("58:2:1:2:3").UnderlineColor; got != RGBColor(1, 2, 3) {
		t.Fatalf("underline = %v", got)
	}
	if got := ghosttySGRStyle("58:2:0:1:2:3").UnderlineColor; got != RGBColor(1, 2, 3) {
		t.Fatalf("underline colorspace = %v", got)
	}
}

func TestGhosttySGRResetUnderlineColor(t *testing.T) {
	st := ghosttySGRStyle("58;2;1;2;3;59")
	if !st.UnderlineColor.IsDefault() {
		t.Fatalf("underline = %v", st.UnderlineColor)
	}
}

func TestGhosttySGRInvisible(t *testing.T) {
	if !ghosttySGRStyle("8").Has(AttrConceal) || ghosttySGRStyle("28").Has(AttrConceal) {
		t.Fatal("invisible")
	}
}

func TestGhosttySGRUnderlineBGAndFG(t *testing.T) {
	st := ghosttySGRStyle("4;38;2;255;247;219;48;2;242;93;147;4")
	if st.Underline() != UnderlineSingle || st.FG != RGBColor(255, 247, 219) || st.BG != RGBColor(242, 93, 147) {
		t.Fatalf("style = %+v", st)
	}
}

func TestGhosttySGRMissingDirectColors(t *testing.T) {
	if !ghosttySGRStyle("38;5").IsDefault() || !ghosttySGRStyle("48;5").IsDefault() {
		t.Fatal("missing color changed style")
	}
}

func TestGhosttySGRDirectColorColorSpace(t *testing.T) {
	if got := ghosttySGRStyle("38:2:0:1:2:3").FG; got != RGBColor(1, 2, 3) {
		t.Fatalf("fg colon = %v", got)
	}
	if got := ghosttySGRStyle("48:2:0:1:2:3").BG; got != RGBColor(1, 2, 3) {
		t.Fatalf("bg colon = %v", got)
	}
	if got := ghosttySGRStyle("58:2:0:1:2:3").UnderlineColor; got != RGBColor(1, 2, 3) {
		t.Fatalf("underline colon = %v", got)
	}
	if got := ghosttySGRStyle("38;2;0;1;2;3").FG; got != RGBColor(0, 1, 2) {
		t.Fatalf("fg semi = %v", got)
	}
	if got := ghosttySGRStyle("48;2;0;1;2;3").BG; got != RGBColor(0, 1, 2) {
		t.Fatalf("bg semi = %v", got)
	}
	if got := ghosttySGRStyle("58;2;0;1;2;3").UnderlineColor; got != RGBColor(0, 1, 2) {
		t.Fatalf("underline semi = %v", got)
	}
}

func TestGhosttySGRDirectColorColonTooMany(t *testing.T) {
	st := ghosttySGRStyle("38:2:0:1:2:3:4;1")
	if !st.FG.IsDefault() || !st.Has(AttrBold) {
		t.Fatalf("style = %+v", st)
	}
}

func TestGhosttySGRDirectColorColonExtraParam(t *testing.T) {
	st := ghosttySGRStyle("38:2:0:1:2:3;1")
	if st.FG != RGBColor(1, 2, 3) || !st.Has(AttrBold) {
		t.Fatalf("style = %+v", st)
	}
	st = ghosttySGRStyle("38:2:1:2:3;1")
	if st.FG != RGBColor(1, 2, 3) || !st.Has(AttrBold) {
		t.Fatalf("style = %+v", st)
	}
}

func TestGhosttySGRKakoune(t *testing.T) {
	st := ghosttySGRStyle("0;4:3;38;2;175;175;215;58:2::190:80:70")
	if st.Underline() != UnderlineCurly || st.FG != RGBColor(175, 175, 215) ||
		st.UnderlineColor != RGBColor(190, 80, 70) {
		t.Fatalf("style = %+v", st)
	}
}

func TestGhosttySGRKakouneAttrs(t *testing.T) {
	st := ghosttySGRStyle("4:3;38;2;51;51;51;48;2;170;170;170;58;2;255;97;136")
	if st.Underline() != UnderlineCurly || st.FG != RGBColor(51, 51, 51) ||
		st.BG != RGBColor(170, 170, 170) || st.UnderlineColor != RGBColor(255, 97, 136) {
		t.Fatalf("style = %+v", st)
	}
}

func TestGhosttySGRTrailingColonShort(t *testing.T) {
	if !ghosttySGRStyle("58:4:").IsDefault() {
		t.Fatal("malformed trailing colon changed style")
	}
}
