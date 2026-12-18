package govt

import (
	"strings"
	"testing"
)

func TestOSCTitleCallbacks(t *testing.T) {
	term := newTest(4, 2)
	var title, icon string
	term.SetCallbacks(Callbacks{
		Title:     func(s string) { title = s },
		IconTitle: func(s string) { icon = s },
	})
	feedTerm(term, "\x1b]0;both\x07")
	if title != "both" || icon != "both" {
		t.Fatalf("OSC 0: %q %q", title, icon)
	}
	feedTerm(term, "\x1b]2;win\x07")
	if title != "win" || term.Title() != "win" {
		t.Fatalf("OSC 2: %q", title)
	}
	feedTerm(term, "\x1b]1;ico\x07")
	if icon != "ico" || term.IconTitle() != "ico" {
		t.Fatalf("OSC 1: %q", icon)
	}
}

func TestOSCPwdVariants(t *testing.T) {
	term := newTest(4, 2)
	var got string
	term.SetCallbacks(Callbacks{Pwd: func(s string) { got = s }})

	feedTerm(term, "\x1b]7;file:///home/me\x07")
	if term.Pwd() != "/home/me" || got != "/home/me" {
		t.Fatalf("pwd = %q / %q", term.Pwd(), got)
	}
	feedTerm(term, "\x1b]7;file:///C:/work\x07")
	if term.Pwd() != "C:/work" {
		t.Fatalf("windows pwd = %q", term.Pwd())
	}
	feedTerm(term, "\x1b]7;plain text\x07")
	if term.Pwd() != "plain text" {
		t.Fatalf("fallback pwd = %q", term.Pwd())
	}
}

func TestOSCHyperlinks(t *testing.T) {
	term := newTest(6, 2)
	if id, uri := term.ActiveHyperlink(); id != 0 || uri != "" {
		t.Fatal("initial hyperlink")
	}
	feedTerm(term, "\x1b]8;id=1;http://a\x1b\\x")
	id, uri := term.ActiveHyperlink()
	if id == 0 || uri != "http://a" {
		t.Fatalf("active = %d %q", id, uri)
	}
	if got := term.HyperlinkURI(id); got != "http://a" {
		t.Fatalf("uri = %q", got)
	}
	feedTerm(term, "\x1b]8;id=1;http://b\x1b\\y")
	// Same id with a different URI must become a new link; the old cell
	// keeps resolving to the URI it was written with.
	id2, uri2 := term.ActiveHyperlink()
	if id2 == id || id2 == 0 || uri2 != "http://b" {
		t.Fatalf("id+uri change = %d %q, want new id for http://b", id2, uri2)
	}
	if got := term.HyperlinkURI(id); got != "http://a" {
		t.Fatalf("old cell uri = %q", got)
	}
	feedTerm(term, "\x1b]8;;\x1b\\")
	if id, _ := term.ActiveHyperlink(); id != 0 {
		t.Fatal("hyperlink reset")
	}
	feedTerm(term, "\x1b]8;bad\x07")
	if uri := term.HyperlinkURI(9999); uri != "" {
		t.Fatalf("unknown uri = %q", uri)
	}
}

func TestOSCNotifications(t *testing.T) {
	term := newTest(4, 2)
	var notes []string
	term.SetCallbacks(Callbacks{Notification: func(title, body string) {
		notes = append(notes, title+"|"+body)
	}})
	feedTerm(term, "\x1b]9;hello\x07")
	feedTerm(term, "\x1b]9;4;1;50\x07")
	feedTerm(term, "\x1b]777;notify;title;body\x07")
	feedTerm(term, "\x1b]777;other;x;y\x07")
	if len(notes) != 2 || notes[0] != "|hello" || notes[1] != "title|body" {
		t.Fatalf("notes = %v", notes)
	}
}

func TestOSCDynamicColors(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b]10;rgb:11/22/33\x1b\\")
	if r, g, b := term.DefaultForeground().RGB(); r != 0x11 || g != 0x22 || b != 0x33 {
		t.Fatalf("fg = %d,%d,%d", r, g, b)
	}
	feedTerm(term, "\x1b]10;?\x1b\\")
	if got := string(term.TakeResponses()); !strings.Contains(got, "rgb:1111/2222/3333") {
		t.Fatalf("fg query = %q", got)
	}
	feedTerm(term, "\x1b]11;rgb:44/55/66\x1b\\")
	if r, g, b := term.DefaultBackground().RGB(); r != 0x44 || g != 0x55 || b != 0x66 {
		t.Fatalf("bg = %d,%d,%d", r, g, b)
	}
	feedTerm(term, "\x1b]11;?\x1b\\")
	if got := string(term.TakeResponses()); !strings.Contains(got, "rgb:4444/5555/6666") {
		t.Fatalf("bg query = %q", got)
	}
	feedTerm(term, "\x1b]12;rgb:77/88/99\x1b\\")
	if r, g, b := term.CursorColor().RGB(); r != 0x77 || g != 0x88 || b != 0x99 {
		t.Fatalf("cursor = %d,%d,%d", r, g, b)
	}
	feedTerm(term, "\x1b]12;?\x1b\\")
	if got := string(term.TakeResponses()); !strings.Contains(got, "rgb:7777/8888/9999") {
		t.Fatalf("cursor query = %q", got)
	}
	feedTerm(term, "\x1b]10;not-a-color\x1b\\")
	if r, _, _ := term.DefaultForeground().RGB(); r != 0x11 {
		t.Fatal("invalid color changed fg")
	}
	feedTerm(term, "\x1b]110\x1b\\\x1b]111\x1b\\\x1b]112\x1b\\")
	if r, _, _ := term.DefaultForeground().RGB(); r != 0xe5 {
		t.Fatalf("110 did not reset fg: %x", r)
	}
}

func TestOSCPaletteReset(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b]4;1;rgb:01/02/03;2;rgb:04/05/06\x1b\\")
	if r, g, b := term.PaletteColor(1).RGB(); r != 1 || g != 2 || b != 3 {
		t.Fatalf("palette 1 = %d,%d,%d", r, g, b)
	}
	if r, _, _ := term.PaletteColor(2).RGB(); r != 4 {
		t.Fatalf("palette 2 = %d", r)
	}
	feedTerm(term, "\x1b]104;1\x1b\\")
	if r, _, _ := term.PaletteColor(1).RGB(); r == 1 {
		t.Fatal("104;1 did not reset 1")
	}
	feedTerm(term, "\x1b]4;3;rgb:07/08/09\x1b\\")
	feedTerm(term, "\x1b]104\x1b\\")
	if r, _, _ := term.PaletteColor(3).RGB(); r == 7 {
		t.Fatal("104 did not reset all")
	}
	feedTerm(term, "\x1b]4;300;rgb:01/02/03\x1b\\")
	feedTerm(term, "\x1b]4;1\x1b\\")
}

func TestOSCClipboard(t *testing.T) {
	term := newTest(4, 2)
	var sel string
	var data []byte
	calls := 0
	term.SetCallbacks(Callbacks{
		Clipboard: func(s string, d []byte) { sel, data, calls = s, d, calls+1 },
		ClipboardQuery: func(s string) ([]byte, bool) {
			if s == "c" {
				return []byte("hi"), true
			}
			return nil, false
		},
	})
	feedTerm(term, "\x1b]52;c;aGVsbG8=\x07")
	if sel != "c" || string(data) != "hello" || calls != 1 {
		t.Fatalf("clipboard set = %q %q %d", sel, data, calls)
	}
	feedTerm(term, "\x1b]52;;aGk=\x07")
	if sel != "c" || string(data) != "hi" {
		t.Fatalf("default selection = %q %q", sel, data)
	}
	feedTerm(term, "\x1b]52;c;!!!\x07")
	if calls != 2 {
		t.Fatal("invalid base64 should be ignored")
	}
	feedTerm(term, "\x1b]52;c\x07")
	feedTerm(term, "\x1b]52;c;?\x07")
	if got := string(term.TakeResponses()); got != "\x1b]52;c;aGk=\x1b\\" {
		t.Fatalf("clipboard query = %q", got)
	}
	feedTerm(term, "\x1b]52;p;?\x07")
	if got := string(term.TakeResponses()); got != "" {
		t.Fatalf("unavailable clipboard = %q", got)
	}
}

func TestOSCPromptMarks(t *testing.T) {
	term := newTest(4, 2)
	for _, mark := range []byte{'A', 'B', 'C', 'D'} {
		feedTerm(term, "\x1b]133;"+string(mark)+"\x07")
		if term.PromptMark() != mark {
			t.Fatalf("mark = %q", term.PromptMark())
		}
	}
	feedTerm(term, "\x1b]133;Z\x07")
	if term.PromptMark() != 'D' {
		t.Fatal("invalid mark changed state")
	}
}

func TestOSCMalformed(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1b]abc;x\x07")
	feedTerm(term, "\x1b]999;x\x07")
	feedTerm(term, "\x1b];x\x07")
	feedTerm(term, "\x1b]0;\x07")
	if term.Title() != "" {
		t.Fatalf("title = %q", term.Title())
	}
}

func TestDCSDECRQSSVariants(t *testing.T) {
	term := newTest(80, 24)
	feedTerm(term, "\x1b[1m\x1bP$qm\x1b\\")
	if got := string(term.TakeResponses()); !strings.Contains(got, "0;1m") {
		t.Fatalf("m = %q", got)
	}
	feedTerm(term, "\x1bP$q q\x1b\\")
	if got := string(term.TakeResponses()); got != "\x1bP1$r1 q\x1b\\" {
		t.Fatalf("cursor style = %q", got)
	}
	feedTerm(term, "\x1bP$qs\x1b\\")
	if got := string(term.TakeResponses()); got != "\x1bP0$r\x1b\\" {
		t.Fatalf("slrm disabled = %q", got)
	}
	feedTerm(term, "\x1b[?69h\x1b[3;70s\x1bP$qs\x1b\\")
	if got := string(term.TakeResponses()); got != "\x1bP1$r3;70s\x1b\\" {
		t.Fatalf("slrm = %q", got)
	}
	feedTerm(term, "\x1bP$qx\x1b\\")
	if got := string(term.TakeResponses()); got != "\x1bP0$r\x1b\\" {
		t.Fatalf("unknown = %q", got)
	}
	feedTerm(term, "\x1bP$q\x1b\\")
	if got := string(term.TakeResponses()); got != "\x1bP0$r\x1b\\" {
		t.Fatalf("empty = %q", got)
	}
}

func TestDCSXTGETTCAP(t *testing.T) {
	term := newTest(4, 2)
	feedTerm(term, "\x1bP+q544e\x1b\\")
	if got := string(term.TakeResponses()); !strings.Contains(got, "544E=676F7674") {
		t.Fatalf("TN = %q", got)
	}
	feedTerm(term, "\x1bP+q5A5A\x1b\\")
	if got := string(term.TakeResponses()); got != "\x1bP0+r5A5A\x1b\\" {
		t.Fatalf("unknown = %q", got)
	}
	feedTerm(term, "\x1bP+qzz\x1b\\")
	if got := string(term.TakeResponses()); got != "\x1bP0+rZZ\x1b\\" {
		t.Fatalf("invalid hex = %q", got)
	}
	feedTerm(term, "\x1bP+q\x1b\\")
	feedTerm(term, "\x1bP1;2|data\x1b\\")
	feedTerm(term, "\x1bPqabc\x1b\\")
}

func TestSGRAttributes(t *testing.T) {
	term := newTest(2, 1)
	attrs := []struct {
		code int
		attr Attr
	}{
		{1, AttrBold}, {2, AttrFaint}, {3, AttrItalic}, {5, AttrBlink},
		{6, AttrBlink}, {7, AttrReverse}, {8, AttrConceal},
		{9, AttrStrike}, {53, AttrOverline},
	}
	for _, tc := range attrs {
		term.Reset()
		feedTerm(term, "\x1b["+itoa(tc.code)+"m")
		if term.Screen().Pen().Attrs&tc.attr == 0 {
			t.Fatalf("SGR %d did not set %v", tc.code, tc.attr)
		}
	}
	resets := []struct {
		code int
		attr Attr
	}{
		{22, AttrBold | AttrFaint}, {23, AttrItalic}, {24, AttrUnderline},
		{25, AttrBlink}, {27, AttrReverse}, {28, AttrConceal},
		{29, AttrStrike}, {55, AttrOverline},
	}
	for _, tc := range resets {
		term.Reset()
		feedTerm(term, "\x1b[1;2;3;4;5;6;7;8;9;53m")
		feedTerm(term, "\x1b["+itoa(tc.code)+"m")
		if term.Screen().Pen().Attrs&tc.attr != 0 {
			t.Fatalf("SGR %d did not reset %v", tc.code, tc.attr)
		}
	}
}

func TestSGRUnderlineStyles(t *testing.T) {
	term := newTest(2, 1)
	for u := 0; u <= 5; u++ {
		feedTerm(term, "\x1b[4:"+itoa(u)+"m")
		if got := term.Screen().Pen().Underline(); got != UnderlineStyle(u) {
			t.Fatalf("4:%d = %d", u, got)
		}
	}
	feedTerm(term, "\x1b[4:9m")
	if got := term.Screen().Pen().Underline(); got != UnderlineSingle {
		t.Fatalf("4:9 = %d", got)
	}
}

func TestSGRColors(t *testing.T) {
	term := newTest(2, 1)
	pen := func() Style { return term.Screen().Pen() }

	feedTerm(term, "\x1b[31;44m")
	if !pen().FG.IsPalette() || pen().FG.PaletteIndex() != 1 {
		t.Fatal("31")
	}
	if !pen().BG.IsPalette() || pen().BG.PaletteIndex() != 4 {
		t.Fatal("44")
	}
	feedTerm(term, "\x1b[91;104m")
	if pen().FG.PaletteIndex() != 9 || pen().BG.PaletteIndex() != 12 {
		t.Fatal("bright colors")
	}
	feedTerm(term, "\x1b[39;49m")
	if !pen().FG.IsDefault() || !pen().BG.IsDefault() {
		t.Fatal("39/49")
	}
	feedTerm(term, "\x1b[58;5;4m")
	if !pen().UnderlineColor.IsPalette() || pen().UnderlineColor.PaletteIndex() != 4 {
		t.Fatal("58")
	}
	feedTerm(term, "\x1b[59m")
	if !pen().UnderlineColor.IsDefault() {
		t.Fatal("59")
	}
}

func TestSGRMalformedExtended(t *testing.T) {
	term := newTest(2, 1)
	seqs := []string{
		"\x1b[38;5m", "\x1b[38;2;1m", "\x1b[38;2;1;2m", "\x1b[38;9;1m",
		"\x1b[48:5m", "\x1b[48:2:1m", "\x1b[58;5m", "\x1b[38m", "\x1b[38;m",
	}
	for _, seq := range seqs {
		feedTerm(term, seq+"X")
	}
}

func colorSGR(c Color, base, bright, ext int) []string {
	var b strings.Builder
	appendColorSGR(&b, c, base, bright, ext)
	if b.Len() == 0 {
		return nil
	}
	return strings.Split(strings.TrimPrefix(b.String(), ";"), ";")
}

func TestSGRStringAndColorSGR(t *testing.T) {
	st := Style{
		FG:             PaletteColor(196),
		BG:             RGBColor(1, 2, 3),
		UnderlineColor: PaletteColor(4),
		Attrs:          AttrBold | AttrFaint | AttrItalic | AttrBlink | AttrRapidBlink | AttrReverse | AttrConceal | AttrStrike | AttrOverline,
	}
	st.SetUnderline(UnderlineCurly)
	got := sgrString(st)
	for _, want := range []string{"1", "2", "3", "4:3", "53", "5", "7", "8", "9", "38:5:196", "48:2::1:2:3", "58:5:4"} {
		if !strings.Contains(got, want) {
			t.Fatalf("sgrString missing %q: %q", want, got)
		}
	}
	if colorSGR(ColorDefault, 30, 90, 38) != nil {
		t.Fatal("default color")
	}
	if got := strings.Join(colorSGR(PaletteColor(1), 30, 90, 38), ";"); got != "31" {
		t.Fatalf("base color = %q", got)
	}
	if got := strings.Join(colorSGR(PaletteColor(9), 30, 90, 38), ";"); got != "91" {
		t.Fatalf("bright color = %q", got)
	}
	if got := strings.Join(colorSGR(PaletteColor(16), 30, 90, 38), ";"); got != "38:5:16" {
		t.Fatalf("extended color = %q", got)
	}
}
