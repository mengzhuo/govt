package govt

import (
	"strings"
	"testing"
)

// Ghostty parity tests ported from src/terminal/Parser.zig.
// Each test keeps the original Ghostty test name as a comment.

type ghosttyCSI struct {
	params        []uint16
	sep           []bool
	intermediates []byte
	final         byte
}

type ghosttyCapture struct {
	esc      *ghosttyCSI
	csi      []ghosttyCSI
	osc      []string
	dcs      []ghosttyCSI
	dcsData  []byte
	dcsEnded int
	apc      []string
}

func (h *ghosttyCapture) Print(rune)   {}
func (h *ghosttyCapture) Execute(byte) {}
func (h *ghosttyCapture) CSI(p *CSIParams, inter []byte, final byte) {
	h.csi = append(h.csi, ghosttyCSICopy(p, inter, final))
}
func (h *ghosttyCapture) ESC(inter []byte, final byte) {
	h.esc = &ghosttyCSI{intermediates: append([]byte(nil), inter...), final: final}
}
func (h *ghosttyCapture) OSC(data []byte) {
	h.osc = append(h.osc, string(append([]byte(nil), data...)))
}
func (h *ghosttyCapture) DCS(p *CSIParams, inter []byte, final byte) {
	h.dcs = append(h.dcs, ghosttyCSICopy(p, inter, final))
}
func (h *ghosttyCapture) DCSData(b byte) { h.dcsData = append(h.dcsData, b) }
func (h *ghosttyCapture) DCSEnd()        { h.dcsEnded++ }
func (h *ghosttyCapture) APCStart()      { h.apc = append(h.apc, "") }
func (h *ghosttyCapture) APCData(b byte) {
	if len(h.apc) == 0 {
		h.apc = append(h.apc, "")
	}
	h.apc[len(h.apc)-1] += string(b)
}
func (h *ghosttyCapture) APCEnd() {}

func ghosttyCSICopy(p *CSIParams, inter []byte, final byte) ghosttyCSI {
	c := ghosttyCSI{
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

func ghosttyFeed(seq string) (*ghosttyCapture, State) {
	h := &ghosttyCapture{}
	p := NewParser(h)
	p.WriteString(seq)
	return h, p.State()
}

func ghosttyExpectParams(t *testing.T, got ghosttyCSI, want []uint16, sep []bool) {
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

func TestGhosttyParserESCCharset(t *testing.T) {
	h, st := ghosttyFeed("\x1b(B")
	if st != StateGround || h.esc == nil || h.esc.final != 'B' ||
		len(h.esc.intermediates) != 1 || h.esc.intermediates[0] != '(' {
		t.Fatalf("state=%v esc=%+v", st, h.esc)
	}
}

func TestGhosttyParserCSIEmpty(t *testing.T) {
	h, st := ghosttyFeed("\x1b[H")
	if st != StateGround || len(h.csi) != 1 || h.csi[0].final != 'H' || len(h.csi[0].params) != 0 {
		t.Fatalf("state=%v csi=%+v", st, h.csi)
	}
}

func TestGhosttyParserCSIParams(t *testing.T) {
	h, st := ghosttyFeed("\x1b[1;4H")
	if st != StateGround || len(h.csi) != 1 {
		t.Fatalf("state=%v csi=%+v", st, h.csi)
	}
	ghosttyExpectParams(t, h.csi[0], []uint16{1, 4}, []bool{false, false})
}

func TestGhosttyParserSGRColon(t *testing.T) {
	h, _ := ghosttyFeed("\x1b[38:2m")
	ghosttyExpectParams(t, h.csi[0], []uint16{38, 2}, []bool{true, false})
}

func TestGhosttyParserSGRColonThenSemicolon(t *testing.T) {
	h, _ := ghosttyFeed("\x1b[48:2m\x1b[H")
	if len(h.csi) != 2 || h.csi[0].final != 'm' || h.csi[1].final != 'H' {
		t.Fatalf("csi = %+v", h.csi)
	}
}

func TestGhosttyParserSGRMixedColonSemicolon(t *testing.T) {
	h, _ := ghosttyFeed("\x1b[38:5:1;48:5:0m")
	if len(h.csi) != 1 || h.csi[0].final != 'm' || len(h.csi[0].params) != 6 {
		t.Fatalf("csi = %+v", h.csi)
	}
}

func TestGhosttyParserSGRRGB(t *testing.T) {
	h, _ := ghosttyFeed("\x1b[48:2:240:143:104m")
	ghosttyExpectParams(t, h.csi[0], []uint16{48, 2, 240, 143, 104}, []bool{true, true, true, true, false})
}

func TestGhosttyParserSGRUnderlineColon(t *testing.T) {
	h, _ := ghosttyFeed("\x1b[4:3m")
	ghosttyExpectParams(t, h.csi[0], []uint16{4, 3}, []bool{true, false})
}

func TestGhosttyParserSGRBlankColon(t *testing.T) {
	h, _ := ghosttyFeed("\x1b[58:2::240:143:104m")
	ghosttyExpectParams(t, h.csi[0], []uint16{58, 2, 0, 240, 143, 104}, []bool{true, true, true, true, true, false})
}

func TestGhosttyParserSGRKakoune(t *testing.T) {
	h, _ := ghosttyFeed("\x1b[;4:3;38;2;175;175;215;58:2::190:80:70m")
	want := []uint16{0, 4, 3, 38, 2, 175, 175, 215, 58, 2, 0, 190, 80, 70}
	sep := []bool{false, true, false, false, false, false, false, false, true, true, true, true, true, false}
	ghosttyExpectParams(t, h.csi[0], want, sep)
}

func TestGhosttyParserSGRKakouneAttrs(t *testing.T) {
	h, _ := ghosttyFeed("\x1b[4:3;38;2;51;51;51;48;2;170;170;170;58;2;255;97;136m")
	want := []uint16{4, 3, 38, 2, 51, 51, 51, 48, 2, 170, 170, 170, 58, 2, 255, 97, 136}
	sep := []bool{true, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false}
	ghosttyExpectParams(t, h.csi[0], want, sep)
}

func TestGhosttyParserColonNonMFinal(t *testing.T) {
	_, st := ghosttyFeed("\x1b[38:2h")
	if st != StateGround {
		t.Fatalf("state = %v", st)
	}
}

func TestGhosttyParserDECRQM(t *testing.T) {
	h, _ := ghosttyFeed("\x1b[?2026$p")
	if len(h.csi) != 1 || h.csi[0].final != 'p' || len(h.csi[0].params) != 1 ||
		h.csi[0].params[0] != 2026 || len(h.csi[0].intermediates) != 2 ||
		h.csi[0].intermediates[0] != '?' || h.csi[0].intermediates[1] != '$' {
		t.Fatalf("csi = %+v", h.csi)
	}
}

func TestGhosttyParserCursorStyle(t *testing.T) {
	h, _ := ghosttyFeed("\x1b[3 q")
	if len(h.csi) != 1 || h.csi[0].final != 'q' || len(h.csi[0].params) != 1 ||
		h.csi[0].params[0] != 3 || len(h.csi[0].intermediates) != 1 || h.csi[0].intermediates[0] != ' ' {
		t.Fatalf("csi = %+v", h.csi)
	}
}

func TestGhosttyParserTooManyParams(t *testing.T) {
	seq := "\x1b[" + strings.Repeat("1;", 100) + "1C"
	h, st := ghosttyFeed(seq)
	if st != StateGround || len(h.csi) != 0 {
		t.Fatalf("state=%v csi=%+v", st, h.csi)
	}
}

func TestGhosttyParserMaxParams(t *testing.T) {
	for max := 1; max <= MaxParams; max++ {
		h, _ := ghosttyFeed("\x1b[" + strings.Repeat("1;", max-1) + "2H")
		if len(h.csi) != 1 || len(h.csi[0].params) != max || h.csi[0].params[max-1] != 2 {
			t.Fatalf("max %d: csi=%+v", max, h.csi)
		}
	}
}

func TestGhosttyParserBeyondMaxParams(t *testing.T) {
	h, _ := ghosttyFeed("\x1b[" + strings.Repeat("1;", MaxParams+1) + "2H")
	if len(h.csi) != 0 {
		t.Fatalf("overflow csi = %+v", h.csi)
	}
}

func TestGhosttyParserDCSXTGETTCAP(t *testing.T) {
	h, st := ghosttyFeed("\x1bP+q")
	if st != StateDCSPassthrough || len(h.dcs) != 1 || h.dcs[0].final != 'q' ||
		len(h.dcs[0].params) != 0 || len(h.dcs[0].intermediates) != 1 || h.dcs[0].intermediates[0] != '+' {
		t.Fatalf("state=%v dcs=%+v", st, h.dcs)
	}
}

func TestGhosttyParserDCSParams(t *testing.T) {
	h, st := ghosttyFeed("\x1bP1000p")
	if st != StateDCSPassthrough || len(h.dcs) != 1 || h.dcs[0].final != 'p' {
		t.Fatalf("state=%v dcs=%+v", st, h.dcs)
	}
	ghosttyExpectParams(t, h.dcs[0], []uint16{1000}, []bool{false})
}

func TestGhosttyParserDCSTooManyParams(t *testing.T) {
	h, _ := ghosttyFeed("\x1bP6" + strings.Repeat(";", MaxParams) + "7p")
	if len(h.dcs) != 0 {
		t.Fatalf("overflow dcs = %+v", h.dcs)
	}
}

func TestGhosttyParserOSCTitle(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 2})
	term.WriteString("\x1b]0;abc\x07")
	if got := term.Title(); got != "abc" {
		t.Fatalf("title = %q", got)
	}
}

func TestGhosttyParserOSCTitleST(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 2})
	term.WriteString("\x1b]0;abc\x1b\\")
	if got := term.Title(); got != "abc" {
		t.Fatalf("title = %q", got)
	}
}

func TestGhosttyParserOSC112(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 2})
	term.SetDefaultColors(RGBColor(1, 2, 3), RGBColor(4, 5, 6), RGBColor(7, 8, 9))
	term.WriteString("\x1b]112\x07")
	if got := term.CursorColor(); got != RGBColor(0xe5, 0xe5, 0xe5) {
		t.Fatalf("cursor color = %v", got)
	}
}

func TestGhosttyParserOSC104Empty(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 2})
	term.SetPaletteColor(1, RGBColor(9, 8, 7))
	term.WriteString("\x1b]104\x07")
	def := DefaultPalette()
	if got := term.PaletteColor(1); got != def[1] {
		t.Fatalf("palette 1 = %v, want %v", got, def[1])
	}
}

func TestGhosttyParserOSC105Empty(t *testing.T) {
	h, _ := ghosttyFeed("\x1b]105\x07")
	if len(h.osc) != 1 || h.osc[0] != "105" {
		t.Fatalf("osc = %#v", h.osc)
	}
}
