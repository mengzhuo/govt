package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func sgrStyle(seq string) Style {
	term := New(Options{Cols: 4, Rows: 1})
	term.WriteString("\x1b[" + seq + "m")
	return term.Screen().Pen()
}

func TestSGRAttributeCompat(t *testing.T) {
	if AttrBold == 0 || UnderlineSingle == UnderlineNone {
		t.Fatal("attribute constants")
	}
}

// Ghostty: "sgr: Parser"
func TestSGRParser(t *testing.T) {
	if !sgrStyle("").IsDefault() || !sgrStyle("0").IsDefault() {
		t.Fatal("empty SGR")
	}
	if got := sgrStyle("38;2;40;44;52").FG; got != RGBColor(40, 44, 52) {
		t.Fatalf("fg = %v", got)
	}
	if got := sgrStyle("38;2;44;52").FG; !got.IsDefault() {
		t.Fatalf("short fg = %v", got)
	}
	if got := sgrStyle("48;2;40;44;52").BG; got != RGBColor(40, 44, 52) {
		t.Fatalf("bg = %v", got)
	}
	if got := sgrStyle("48;2;44;52").BG; !got.IsDefault() {
		t.Fatalf("short bg = %v", got)
	}
}

func TestSGRParserMultiple(t *testing.T) {
	if got := sgrStyle("0;38;2;40;44;52").FG; got != RGBColor(40, 44, 52) {
		t.Fatalf("fg = %v", got)
	}
}

func TestSGRUnsupportedColon(t *testing.T) {
	st := sgrStyle("0:4;1")
	if !st.Has(AttrBold) || st.Underline() != UnderlineNone {
		t.Fatalf("style = %+v", st)
	}
	st = sgrStyle("0:4:2;1")
	if !st.Has(AttrBold) || st.Underline() != UnderlineNone {
		t.Fatalf("style = %+v", st)
	}
}

func TestSGRBoldItalicUnderline(t *testing.T) {
	if !sgrStyle("1").Has(AttrBold) || sgrStyle("22").Has(AttrBold) {
		t.Fatal("bold")
	}
	if !sgrStyle("3").Has(AttrItalic) || sgrStyle("23").Has(AttrItalic) {
		t.Fatal("italic")
	}
	if sgrStyle("4").Underline() != UnderlineSingle || sgrStyle("24").Underline() != UnderlineNone {
		t.Fatal("underline")
	}
}

func TestSGRUnderlineStyles(t *testing.T) {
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
		if got := sgrStyle(tc.seq).Underline(); got != tc.want {
			t.Errorf("%s = %v, want %v", tc.seq, got, tc.want)
		}
	}
}

func TestSGRUnderlineStyleWithMore(t *testing.T) {
	st := sgrStyle("4:2;1")
	if st.Underline() != UnderlineDouble || !st.Has(AttrBold) {
		t.Fatalf("style = %+v", st)
	}
}

func TestSGRUnderlineStyleTooManyColons(t *testing.T) {
	st := sgrStyle("4:2:3;1")
	if st.Underline() != UnderlineNone || !st.Has(AttrBold) {
		t.Fatalf("style = %+v", st)
	}
}

func TestSGRBlinkInverseStrike(t *testing.T) {
	if !sgrStyle("5").Has(AttrBlink) || !sgrStyle("6").Has(AttrBlink) {
		t.Fatal("blink")
	}
	if sgrStyle("25").Has(AttrBlink) {
		t.Fatal("reset blink")
	}
	if !sgrStyle("7").Has(AttrReverse) || sgrStyle("27").Has(AttrReverse) {
		t.Fatal("inverse")
	}
	if !sgrStyle("9").Has(AttrStrike) || sgrStyle("29").Has(AttrStrike) {
		t.Fatal("strike")
	}
}

func TestSGR8Color(t *testing.T) {
	if got := sgrStyle("31").FG; got != PaletteColor(1) {
		t.Fatalf("fg = %v", got)
	}
	if got := sgrStyle("43").BG; got != PaletteColor(3) {
		t.Fatalf("bg = %v", got)
	}
	if got := sgrStyle("90").FG; got != PaletteColor(8) {
		t.Fatalf("bright fg = %v", got)
	}
	if got := sgrStyle("103").BG; got != PaletteColor(11) {
		t.Fatalf("bright bg = %v", got)
	}
}

func TestSGR256Color(t *testing.T) {
	if got := sgrStyle("38;5;161").FG; got != PaletteColor(161) {
		t.Fatalf("fg = %v", got)
	}
	if got := sgrStyle("48;5;236").BG; got != PaletteColor(236) {
		t.Fatalf("bg = %v", got)
	}
	if got := sgrStyle("58;5;9").UnderlineColor; got != PaletteColor(9) {
		t.Fatalf("underline = %v", got)
	}
}

func TestSGRDirectColors(t *testing.T) {
	if got := sgrStyle("48:2:1:2:3").BG; got != RGBColor(1, 2, 3) {
		t.Fatalf("bg = %v", got)
	}
	if got := sgrStyle("58:2:1:2:3").UnderlineColor; got != RGBColor(1, 2, 3) {
		t.Fatalf("underline = %v", got)
	}
	if got := sgrStyle("58:2:0:1:2:3").UnderlineColor; got != RGBColor(1, 2, 3) {
		t.Fatalf("underline colorspace = %v", got)
	}
}

func TestSGRResetUnderlineColor(t *testing.T) {
	st := sgrStyle("58;2;1;2;3;59")
	if !st.UnderlineColor.IsDefault() {
		t.Fatalf("underline = %v", st.UnderlineColor)
	}
}

func TestSGRInvisible(t *testing.T) {
	if !sgrStyle("8").Has(AttrConceal) || sgrStyle("28").Has(AttrConceal) {
		t.Fatal("invisible")
	}
}

func TestSGRUnderlineBGAndFG(t *testing.T) {
	st := sgrStyle("4;38;2;255;247;219;48;2;242;93;147;4")
	if st.Underline() != UnderlineSingle || st.FG != RGBColor(255, 247, 219) || st.BG != RGBColor(242, 93, 147) {
		t.Fatalf("style = %+v", st)
	}
}

func TestSGRMissingDirectColors(t *testing.T) {
	if !sgrStyle("38;5").IsDefault() || !sgrStyle("48;5").IsDefault() {
		t.Fatal("missing color changed style")
	}
}

func TestSGRDirectColorColorSpace(t *testing.T) {
	if got := sgrStyle("38:2:0:1:2:3").FG; got != RGBColor(1, 2, 3) {
		t.Fatalf("fg colon = %v", got)
	}
	if got := sgrStyle("48:2:0:1:2:3").BG; got != RGBColor(1, 2, 3) {
		t.Fatalf("bg colon = %v", got)
	}
	if got := sgrStyle("58:2:0:1:2:3").UnderlineColor; got != RGBColor(1, 2, 3) {
		t.Fatalf("underline colon = %v", got)
	}
	if got := sgrStyle("38;2;0;1;2;3").FG; got != RGBColor(0, 1, 2) {
		t.Fatalf("fg semi = %v", got)
	}
	if got := sgrStyle("48;2;0;1;2;3").BG; got != RGBColor(0, 1, 2) {
		t.Fatalf("bg semi = %v", got)
	}
	if got := sgrStyle("58;2;0;1;2;3").UnderlineColor; got != RGBColor(0, 1, 2) {
		t.Fatalf("underline semi = %v", got)
	}
}

func TestSGRDirectColorColonTooMany(t *testing.T) {
	st := sgrStyle("38:2:0:1:2:3:4;1")
	if !st.FG.IsDefault() || !st.Has(AttrBold) {
		t.Fatalf("style = %+v", st)
	}
}

func TestSGRDirectColorColonExtraParam(t *testing.T) {
	st := sgrStyle("38:2:0:1:2:3;1")
	if st.FG != RGBColor(1, 2, 3) || !st.Has(AttrBold) {
		t.Fatalf("style = %+v", st)
	}
	st = sgrStyle("38:2:1:2:3;1")
	if st.FG != RGBColor(1, 2, 3) || !st.Has(AttrBold) {
		t.Fatalf("style = %+v", st)
	}
}

func TestSGRKakoune(t *testing.T) {
	st := sgrStyle("0;4:3;38;2;175;175;215;58:2::190:80:70")
	if st.Underline() != UnderlineCurly || st.FG != RGBColor(175, 175, 215) ||
		st.UnderlineColor != RGBColor(190, 80, 70) {
		t.Fatalf("style = %+v", st)
	}
}

func TestSGRKakouneAttrs(t *testing.T) {
	st := sgrStyle("4:3;38;2;51;51;51;48;2;170;170;170;58;2;255;97;136")
	if st.Underline() != UnderlineCurly || st.FG != RGBColor(51, 51, 51) ||
		st.BG != RGBColor(170, 170, 170) || st.UnderlineColor != RGBColor(255, 97, 136) {
		t.Fatalf("style = %+v", st)
	}
}

func TestSGRTrailingColonShort(t *testing.T) {
	if !sgrStyle("58:4:").IsDefault() {
		t.Fatal("malformed trailing colon changed style")
	}
}
