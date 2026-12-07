package govt

import (
	"bytes"
	"testing"
)

func TestColorMethods(t *testing.T) {
	cases := []struct {
		c    Color
		want string
	}{
		{ColorDefault, "default"},
		{PaletteColor(3), "palette:3"},
		{RGBColor(1, 2, 3), "#010203"},
		{Color(0x10000000), "invalid"},
	}
	for _, tc := range cases {
		if got := tc.c.String(); got != tc.want {
			t.Fatalf("String(%v) = %q, want %q", tc.c, got, tc.want)
		}
	}
	if !ColorDefault.IsDefault() || PaletteColor(0).IsDefault() {
		t.Fatal("default detection")
	}
	if !PaletteColor(7).IsPalette() || PaletteColor(7).IsRGB() {
		t.Fatal("palette detection")
	}
	if !RGBColor(0, 0, 0).IsRGB() || RGBColor(0, 0, 0).IsPalette() {
		t.Fatal("rgb detection")
	}
	if got := PaletteColor(200).PaletteIndex(); got != 200 {
		t.Fatalf("palette index = %d", got)
	}
	if r, g, b := RGBColor(9, 8, 7).RGB(); r != 9 || g != 8 || b != 7 {
		t.Fatalf("rgb = %d,%d,%d", r, g, b)
	}
}

func TestStyleHelpers(t *testing.T) {
	var st Style
	if !st.IsDefault() {
		t.Fatal("zero style should be default")
	}
	for u := UnderlineSingle; u <= UnderlineDashed; u++ {
		st.SetUnderline(u)
		if st.Underline() != u {
			t.Fatalf("underline %d -> %d", u, st.Underline())
		}
	}
	st.ResetUnderline()
	if st.Underline() != UnderlineNone {
		t.Fatal("underline not reset")
	}
	st.Attrs = AttrBold | AttrItalic
	if !st.Has(AttrBold) || st.Has(AttrBold|AttrStrike) {
		t.Fatal("Has")
	}
	st.FG = PaletteColor(196)
	st.BG = RGBColor(1, 2, 3)
	if got := st.SGR(); got != "0;1;3;38:5:196;48:2::1:2:3m" {
		t.Fatalf("SGR = %q", got)
	}
}

func TestParamsAccessors(t *testing.T) {
	p := CSIParams{N: 3}
	p.V[0], p.V[1], p.V[2] = 1, 2, 3
	p.Sep = 1
	if p.Len() != 3 {
		t.Fatalf("len = %d", p.Len())
	}
	if p.Get(0, 9) != 1 || p.Get(2, 9) != 3 || p.Get(5, 9) != 9 || p.Get(-1, 9) != 9 {
		t.Fatal("Get")
	}
	if p.At(9) != 0 || p.At(-1) != 0 || p.At(1) != 2 {
		t.Fatal("At")
	}
	if !p.ColonAfter(0) || p.ColonAfter(1) || p.ColonAfter(-1) || p.ColonAfter(40) {
		t.Fatal("ColonAfter")
	}
}

func TestParserStateString(t *testing.T) {
	states := []State{
		StateGround, StateEscape, StateEscapeIntermediate,
		StateCSIEntry, StateCSIParam, StateCSIIntermediate, StateCSIIgnore,
		StateDCSEntry, StateDCSParam, StateDCSIntermediate, StateDCSPassthrough,
		StateDCSIgnore, StateOSCString, StateSOSPMAPCString, State(99),
	}
	for _, s := range states {
		if s.String() == "" {
			t.Fatalf("state %d has no name", s)
		}
	}
	p := NewParser(&BaseHandler{})
	if p.State() != StateGround {
		t.Fatalf("state = %v", p.State())
	}
}

func TestBaseHandlerNoop(t *testing.T) {
	var h BaseHandler
	h.Print('x')
	h.Execute(1)
	h.CSI(&CSIParams{}, nil, 'm')
	h.ESC(nil, '7')
	h.OSC(nil)
	h.DCS(&CSIParams{}, nil, 'q')
	h.DCSData(1)
	h.DCSEnd()
	h.APCStart()
	h.APCData(1)
	h.APCEnd()
}

func TestTerminalAccessors(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 4})
	scr := term.Screen()
	if scr.Cols() != 10 || scr.Rows() != 4 {
		t.Fatal("size")
	}
	if scr.Cursor().X != 0 || scr.Pen() != (Style{}) {
		t.Fatal("cursor/pen")
	}
	if _, _, left, right := scr.Margins(); left != 0 || right != 9 {
		t.Fatal("margins")
	}
	if term.Autowrap() != true {
		t.Fatal("autowrap default")
	}
	if term.MouseTracking() != MouseTrackingOff {
		t.Fatal("mouse default")
	}

	feedTerm(term, "\x1b[?1h\x1b[?66h\x1b[?1007h\x1b[?1004h\x1b[?1006h\x1b[?1005h\x1b[?2026h\x1b[?5h\x1b[?6h\x1b[4h\x1b[20h\x1b[2h")
	if !term.ApplicationCursorKeys() || !term.ApplicationKeypad() || !term.AlternateScroll() {
		t.Fatal("input modes")
	}
	if !term.FocusEvents() || !term.SGRMouse() || !term.UTF8Mouse() || !term.SynchronizedOutput() {
		t.Fatal("extension modes")
	}
	if !term.ReverseVideo() || !term.OriginMode() || !term.InsertMode() || !term.NewlineMode() || !term.KeyboardLocked() {
		t.Fatal("terminal modes")
	}

	feedTerm(term, "\x1b[?9h")
	if term.MouseTracking() != MouseTrackingX10 {
		t.Fatal("X10 mouse")
	}
	feedTerm(term, "\x1b[?9l\x1b[?1000h")
	if term.MouseTracking() != MouseTrackingButton {
		t.Fatal("button mouse")
	}
	feedTerm(term, "\x1b[?1000l\x1b[?1002h")
	if term.MouseTracking() != MouseTrackingDrag {
		t.Fatal("drag mouse")
	}
	feedTerm(term, "\x1b[?1002l\x1b[?1003h")
	if term.MouseTracking() != MouseTrackingAny {
		t.Fatal("any mouse")
	}

	term.SetDefaultColors(RGBColor(1, 2, 3), RGBColor(4, 5, 6), RGBColor(7, 8, 9))
	if r, g, b := term.DefaultForeground().RGB(); r != 1 || g != 2 || b != 3 {
		t.Fatal("default fg")
	}
	if r, g, b := term.DefaultBackground().RGB(); r != 4 || g != 5 || b != 6 {
		t.Fatal("default bg")
	}
	if r, g, b := term.CursorColor().RGB(); r != 7 || g != 8 || b != 9 {
		t.Fatal("cursor color")
	}

	term.SetPaletteColor(200, RGBColor(10, 20, 30))
	if r, g, b := term.PaletteColor(200).RGB(); r != 10 || g != 20 || b != 30 {
		t.Fatal("set palette color")
	}
	term.SetPaletteColor(-1, RGBColor(1, 1, 1))
	term.SetPaletteColor(300, RGBColor(1, 1, 1))

	term.SetTitle("set-title")
	if term.Title() != "set-title" {
		t.Fatal("SetTitle")
	}
	feedTerm(term, "\x1b]1;icon\x07")
	if term.IconTitle() != "icon" {
		t.Fatal("IconTitle")
	}
	feedTerm(term, "\x1b]133;A\x07")
	if term.PromptMark() != 'A' {
		t.Fatal("PromptMark")
	}

	var buf bytes.Buffer
	term.SetResponseWriter(&buf)
	feedTerm(term, "\x1b[c")
	if buf.Len() == 0 {
		t.Fatal("response writer")
	}
}

func TestScreenAccessorsBounds(t *testing.T) {
	term := newTest(4, 2)
	scr := term.Screen()
	if scr.Cell(-1, 0).Rune != 0 || scr.Cell(0, 5).Rune != 0 {
		t.Fatal("out of range cell")
	}
	if scr.Line(-1) != "" || scr.Line(9) != "" {
		t.Fatal("out of range line")
	}
	if scr.RowWrapped(9) {
		t.Fatal("out of range wrapped")
	}
	if scr.ScrollbackLine(-1) != "" || scr.ScrollbackLine(0) != "" {
		t.Fatal("scrollback line bounds")
	}
	if scr.ScrollbackCell(0, 0).Rune != 0 {
		t.Fatal("scrollback cell bounds")
	}
	if scr.HistoryLine(-1) != "" || scr.HistoryLine(99) != "" {
		t.Fatal("history line bounds")
	}
	if scr.HistoryLen() != 2 {
		t.Fatal("history len")
	}

	feedTerm(term, "a\r\nb\r\nc")
	if got := scr.ScrollbackCell(0, 0).Text(); got != "a" {
		t.Fatalf("scrollback cell = %q", got)
	}
}

func TestCellResetAndText(t *testing.T) {
	c := Cell{Rune: 'x', Combining: NewGrapheme('\u0301'), Wide: true, Cont: false}
	if c.Text() != "x\u0301" {
		t.Fatalf("text = %q", c.Text())
	}
	c2 := c.Reset(Style{BG: RGBColor(1, 2, 3)})
	if c2.Rune != 0 || c2.Wide || c2.Cont || c2.Style.BG.IsDefault() {
		t.Fatalf("reset = %+v", c2)
	}
	if (Cell{Cont: true}).Text() != "" {
		t.Fatal("cont text")
	}
	if (Cell{}).Text() != " " {
		t.Fatal("blank text")
	}
}

func TestParseColorSpec(t *testing.T) {
	ok := []struct {
		spec    string
		r, g, b uint8
	}{
		{"#abc", 0xaa, 0xbb, 0xcc},
		{"#a1b2c3", 0xa1, 0xb2, 0xc3},
		{"rgb:1/2/3", 0x11, 0x22, 0x33},
		{"rgb:ff/00/80", 0xff, 0x00, 0x80},
		{"rgb:fff/000/fff", 0xff, 0x00, 0xff},
		{"rgb:ffff/0000/ffff", 0xff, 0x00, 0xff},
	}
	for _, tc := range ok {
		c, good := parseColorSpec(tc.spec)
		if !good {
			t.Fatalf("%q rejected", tc.spec)
		}
		r, g, b := c.RGB()
		if r != tc.r || g != tc.g || b != tc.b {
			t.Fatalf("%q = %d,%d,%d", tc.spec, r, g, b)
		}
	}
	for _, bad := range []string{"", "bogus", "#12", "#12345", "rgb:1/2", "rgb:12/xx/34", "rgb:12345/0/0"} {
		if _, good := parseColorSpec(bad); good {
			t.Fatalf("%q accepted", bad)
		}
	}
}

func TestFormatColor(t *testing.T) {
	if got := formatColor(ColorDefault); got != "rgb:0000/0000/0000" {
		t.Fatalf("default = %q", got)
	}
	if got := formatColor(PaletteColor(1)); got != "rgb:0000/0000/0000" {
		t.Fatalf("palette = %q", got)
	}
	if got := formatColor(RGBColor(1, 2, 3)); got != "rgb:0101/0202/0303" {
		t.Fatalf("rgb = %q", got)
	}
}

func TestRuneWidth(t *testing.T) {
	cases := []struct {
		r    rune
		want int
	}{
		{0, 0}, {0x1b, 0}, {0x7f, 0}, {0x9b, 0},
		{'a', 1}, {'你', 2}, {'\u0301', 0}, {'\u200d', 0},
		{'\ufe0f', 0}, {'\U0001f1e8', 2}, {'\U00020000', 2},
	}
	for _, tc := range cases {
		if got := runeWidth(tc.r); got != tc.want {
			t.Fatalf("runeWidth(%U) = %d, want %d", tc.r, got, tc.want)
		}
	}
}

func TestCharsetHelpers(t *testing.T) {
	if cs, ok := DesignateCharset('B'); !ok || cs != CharsetASCII {
		t.Fatal("B")
	}
	if cs, ok := DesignateCharset('A'); !ok || cs != CharsetUK {
		t.Fatal("A")
	}
	if cs, ok := DesignateCharset('0'); !ok || cs != CharsetDECSpecial {
		t.Fatal("0")
	}
	if _, ok := DesignateCharset('Z'); ok {
		t.Fatal("Z should be unknown")
	}
	if got := CharsetUK.Map('#'); got != '£' {
		t.Fatalf("UK map = %q", got)
	}
	if got := CharsetDECSpecial.Map('x'); got != '≤' {
		t.Fatalf("DEC map = %q", got)
	}
	if got := CharsetASCII.Map('x'); got != 'x' {
		t.Fatalf("ASCII map = %q", got)
	}
	if got := CharsetDECSpecial.Map('你'); got != '你' {
		t.Fatal("non-ascii map")
	}
}
