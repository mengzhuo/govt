package govt_test

import . "github.com/mengzhuo/govt"

import (
	"strings"
	"testing"
)

// Ghostty parity tests ported from src/terminal/Parser.zig.
// Each test keeps the original Ghostty test name as a comment.

type recordedCSI struct {
	params        []uint16
	sep           []bool
	intermediates []byte
	final         byte
}

type capture struct {
	esc      *recordedCSI
	csi      []recordedCSI
	osc      []string
	dcs      []recordedCSI
	dcsData  []byte
	apc      []string
	dcsEnded int
}

func (h *capture) Print(rune)   {}
func (h *capture) Execute(byte) {}
func (h *capture) CSI(p *CSIParams, inter []byte, final byte) {
	h.csi = append(h.csi, copyCSI(p, inter, final))
}
func (h *capture) ESC(inter []byte, final byte) {
	h.esc = &recordedCSI{intermediates: append([]byte(nil), inter...), final: final}
}
func (h *capture) OSC(data []byte) {
	h.osc = append(h.osc, string(append([]byte(nil), data...)))
}
func (h *capture) DCS(p *CSIParams, inter []byte, final byte) {
	h.dcs = append(h.dcs, copyCSI(p, inter, final))
}
func (h *capture) DCSData(b byte) { h.dcsData = append(h.dcsData, b) }
func (h *capture) DCSEnd()        { h.dcsEnded++ }
func (h *capture) APCStart()      { h.apc = append(h.apc, "") }
func (h *capture) APCData(b byte) {
	if len(h.apc) == 0 {
		h.apc = append(h.apc, "")
	}
	h.apc[len(h.apc)-1] += string(b)
}
func (h *capture) APCEnd() {}

func copyCSI(p *CSIParams, inter []byte, final byte) recordedCSI {
	c := recordedCSI{
		params:        make([]uint16, p.N),
		sep:           make([]bool, p.N),
		intermediates: append([]byte(nil), inter...),
		final:         final,
	}
	for i := 0; i < p.N; i++ {
		c.params[i] = p.At(i)
		c.sep[i] = p.ColonAfter(i)
	}
	return c
}

func feedAll(seq string) (*capture, State) {
	h := &capture{}
	p := NewParser(h)
	p.WriteString(seq)
	return h, p.State()
}

func expectParams(t *testing.T, got recordedCSI, want []uint16, sep []bool) {
	t.Helper()
	if len(got.params) != len(want) {
		t.Fatalf("params = %v, want %v", got.params, want)
	}
	for i := range want {
		if got.params[i] != want[i] {
			t.Fatalf("param %d = %d, want %d", i, got.params[i], want[i])
		}
		if got.sep[i] != sep[i] {
			t.Fatalf("sep %d = %v, want %v", i, got.sep[i], sep[i])
		}
	}
}

func TestParserESCCharset(t *testing.T) {
	h, st := feedAll("\x1b(B")
	if st != StateGround || h.esc == nil || h.esc.final != 'B' ||
		len(h.esc.intermediates) != 1 || h.esc.intermediates[0] != '(' {
		t.Fatalf("state=%v esc=%+v", st, h.esc)
	}
}

func TestParserCSIEmpty(t *testing.T) {
	h, st := feedAll("\x1b[H")
	if st != StateGround || len(h.csi) != 1 || h.csi[0].final != 'H' || len(h.csi[0].params) != 0 {
		t.Fatalf("state=%v csi=%+v", st, h.csi)
	}
}

func TestParserCSIParams(t *testing.T) {
	h, st := feedAll("\x1b[1;4H")
	if st != StateGround || len(h.csi) != 1 {
		t.Fatalf("state=%v csi=%+v", st, h.csi)
	}
	expectParams(t, h.csi[0], []uint16{1, 4}, []bool{false, false})
}

func TestParserSGRColon(t *testing.T) {
	h, _ := feedAll("\x1b[38:2m")
	expectParams(t, h.csi[0], []uint16{38, 2}, []bool{true, false})
}

func TestParserSGRColonThenSemicolon(t *testing.T) {
	h, _ := feedAll("\x1b[48:2m\x1b[H")
	if len(h.csi) != 2 || h.csi[0].final != 'm' || h.csi[1].final != 'H' {
		t.Fatalf("csi = %+v", h.csi)
	}
}

func TestParserSGRMixedColonSemicolon(t *testing.T) {
	h, _ := feedAll("\x1b[38:5:1;48:5:0m")
	if len(h.csi) != 1 || h.csi[0].final != 'm' || len(h.csi[0].params) != 6 {
		t.Fatalf("csi = %+v", h.csi)
	}
}

func TestParserSGRRGB(t *testing.T) {
	h, _ := feedAll("\x1b[48:2:240:143:104m")
	expectParams(t, h.csi[0], []uint16{48, 2, 240, 143, 104}, []bool{true, true, true, true, false})
}

func TestParserSGRUnderlineColon(t *testing.T) {
	h, _ := feedAll("\x1b[4:3m")
	expectParams(t, h.csi[0], []uint16{4, 3}, []bool{true, false})
}

func TestParserSGRBlankColon(t *testing.T) {
	h, _ := feedAll("\x1b[58:2::240:143:104m")
	expectParams(t, h.csi[0], []uint16{58, 2, 0, 240, 143, 104}, []bool{true, true, true, true, true, false})
}

func TestParserSGRKakoune(t *testing.T) {
	h, _ := feedAll("\x1b[;4:3;38;2;175;175;215;58:2::190:80:70m")
	want := []uint16{0, 4, 3, 38, 2, 175, 175, 215, 58, 2, 0, 190, 80, 70}
	sep := []bool{false, true, false, false, false, false, false, false, true, true, true, true, true, false}
	expectParams(t, h.csi[0], want, sep)
}

func TestParserSGRKakouneAttrs(t *testing.T) {
	h, _ := feedAll("\x1b[4:3;38;2;51;51;51;48;2;170;170;170;58;2;255;97;136m")
	want := []uint16{4, 3, 38, 2, 51, 51, 51, 48, 2, 170, 170, 170, 58, 2, 255, 97, 136}
	sep := []bool{true, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false}
	expectParams(t, h.csi[0], want, sep)
}

func TestParserColonNonMFinal(t *testing.T) {
	_, st := feedAll("\x1b[38:2h")
	if st != StateGround {
		t.Fatalf("state = %v", st)
	}
}

func TestParserDECRQM(t *testing.T) {
	h, _ := feedAll("\x1b[?2026$p")
	if len(h.csi) != 1 || h.csi[0].final != 'p' || len(h.csi[0].params) != 1 ||
		h.csi[0].params[0] != 2026 || len(h.csi[0].intermediates) != 2 ||
		h.csi[0].intermediates[0] != '?' || h.csi[0].intermediates[1] != '$' {
		t.Fatalf("csi = %+v", h.csi)
	}
}

func TestParserCursorStyle(t *testing.T) {
	h, _ := feedAll("\x1b[3 q")
	if len(h.csi) != 1 || h.csi[0].final != 'q' || len(h.csi[0].params) != 1 ||
		h.csi[0].params[0] != 3 || len(h.csi[0].intermediates) != 1 || h.csi[0].intermediates[0] != ' ' {
		t.Fatalf("csi = %+v", h.csi)
	}
}

func TestParserTooManyParams(t *testing.T) {
	seq := "\x1b[" + strings.Repeat("1;", 100) + "1C"
	h, st := feedAll(seq)
	if st != StateGround || len(h.csi) != 0 {
		t.Fatalf("state=%v csi=%+v", st, h.csi)
	}
}

func TestParserMaxParams(t *testing.T) {
	for max := 1; max <= MaxParams; max++ {
		h, _ := feedAll("\x1b[" + strings.Repeat("1;", max-1) + "2H")
		if len(h.csi) != 1 || len(h.csi[0].params) != max || h.csi[0].params[max-1] != 2 {
			t.Fatalf("max %d: csi=%+v", max, h.csi)
		}
	}
}

func TestParserBeyondMaxParams(t *testing.T) {
	h, _ := feedAll("\x1b[" + strings.Repeat("1;", MaxParams+1) + "2H")
	if len(h.csi) != 0 {
		t.Fatalf("overflow csi = %+v", h.csi)
	}
}

func TestParserDCSXTGETTCAP(t *testing.T) {
	h, st := feedAll("\x1bP+q")
	if st != StateDCSPassthrough || len(h.dcs) != 1 || h.dcs[0].final != 'q' ||
		len(h.dcs[0].params) != 0 || len(h.dcs[0].intermediates) != 1 || h.dcs[0].intermediates[0] != '+' {
		t.Fatalf("state=%v dcs=%+v", st, h.dcs)
	}
}

func TestParserDCSParams(t *testing.T) {
	h, st := feedAll("\x1bP1000p")
	if st != StateDCSPassthrough || len(h.dcs) != 1 || h.dcs[0].final != 'p' {
		t.Fatalf("state=%v dcs=%+v", st, h.dcs)
	}
	expectParams(t, h.dcs[0], []uint16{1000}, []bool{false})
}

func TestParserDCSTooManyParams(t *testing.T) {
	h, _ := feedAll("\x1bP6" + strings.Repeat(";", MaxParams) + "7p")
	if len(h.dcs) != 0 {
		t.Fatalf("overflow dcs = %+v", h.dcs)
	}
}

func TestParserOSCTitle(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 2})
	term.WriteString("\x1b]0;abc\x07")
	if got := term.Title(); got != "abc" {
		t.Fatalf("title = %q", got)
	}
}

func TestParserOSCTitleST(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 2})
	term.WriteString("\x1b]0;abc\x1b\\")
	if got := term.Title(); got != "abc" {
		t.Fatalf("title = %q", got)
	}
}

func TestParserOSC112(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 2})
	term.SetDefaultColors(RGBColor(1, 2, 3), RGBColor(4, 5, 6), RGBColor(7, 8, 9))
	term.WriteString("\x1b]112\x07")
	if got := term.CursorColor(); got != RGBColor(0xe5, 0xe5, 0xe5) {
		t.Fatalf("cursor color = %v", got)
	}
}

func TestParserOSC104Empty(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 2})
	term.SetPaletteColor(1, RGBColor(9, 8, 7))
	term.WriteString("\x1b]104\x07")
	def := DefaultPalette()
	if got := term.PaletteColor(1); got != def[1] {
		t.Fatalf("palette 1 = %v, want %v", got, def[1])
	}
}

func TestParserOSC105Empty(t *testing.T) {
	h, _ := feedAll("\x1b]105\x07")
	if len(h.osc) != 1 || h.osc[0] != "105" {
		t.Fatalf("osc = %#v", h.osc)
	}
}
