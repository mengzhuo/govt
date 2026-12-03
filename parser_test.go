package govt

import (
	"testing"
)

type record struct {
	prints []rune
	exec   []byte
	csi    []string
	esc    []string
	osc    []string
	dcs    []string
	dcsPut []byte
	apc    []string
}

func (r *record) Print(ch rune)  { r.prints = append(r.prints, ch) }
func (r *record) Execute(b byte) { r.exec = append(r.exec, b) }
func (r *record) CSI(p *CSIParams, i []byte, f byte) {
	r.csi = append(r.csi, formatSeq(p, i, f))
}
func (r *record) ESC(i []byte, f byte) { r.esc = append(r.esc, string(i)+string(f)) }
func (r *record) OSC(data []byte)      { r.osc = append(r.osc, string(data)) }
func (r *record) DCS(p *CSIParams, i []byte, f byte) {
	r.dcs = append(r.dcs, formatSeq(p, i, f))
}
func (r *record) DCSData(b byte) { r.dcsPut = append(r.dcsPut, b) }
func (r *record) DCSEnd()        {}
func (r *record) APCStart()      { r.apc = append(r.apc, "") }
func (r *record) APCData(b byte) {
	if len(r.apc) > 0 {
		r.apc[len(r.apc)-1] += string(b)
	}
}
func (r *record) APCEnd() {}

func formatSeq(p *CSIParams, i []byte, f byte) string {
	s := string(i)
	for n := 0; n < p.N; n++ {
		if n > 0 {
			if p.ColonAfter(n - 1) {
				s += ":"
			} else {
				s += ";"
			}
		}
		s += itoa(int(p.V[n]))
	}
	return s + string(f)
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}

func feed(s string) *record {
	r := &record{}
	p := NewParser(r)
	p.WriteString(s)
	return r
}

func TestParserPrint(t *testing.T) {
	r := feed("hello")
	if string(r.prints) != "hello" {
		t.Fatalf("prints = %q", string(r.prints))
	}
}

func TestParserExecute(t *testing.T) {
	r := feed("a\r\nb")
	if string(r.prints) != "ab" {
		t.Fatalf("prints = %q", string(r.prints))
	}
	if len(r.exec) != 2 || r.exec[0] != '\r' || r.exec[1] != '\n' {
		t.Fatalf("exec = %v", r.exec)
	}
}

func TestParserCSI(t *testing.T) {
	r := feed("\x1b[1;4H")
	if len(r.csi) != 1 || r.csi[0] != "1;4H" {
		t.Fatalf("csi = %v", r.csi)
	}
}

func TestParserCSIDefault(t *testing.T) {
	r := feed("\x1b[H")
	if len(r.csi) != 1 || r.csi[0] != "H" {
		t.Fatalf("csi = %v", r.csi)
	}
}

func TestParserSGRColon(t *testing.T) {
	r := feed("\x1b[38:2::240:143:104m")
	if len(r.csi) != 1 || r.csi[0] != "38:2:0:240:143:104m" {
		t.Fatalf("csi = %v", r.csi)
	}
}

func TestParserSGRMixed(t *testing.T) {
	r := feed("\x1b[;4:3;38;2;175;175;215;58:2::190:80:70m")
	want := "0;4:3;38;2;175;175;215;58:2:0:190:80:70m"
	if len(r.csi) != 1 || r.csi[0] != want {
		t.Fatalf("csi = %v", r.csi)
	}
}

func TestParserOSC(t *testing.T) {
	r := feed("\x1b]0;title\x07")
	if len(r.osc) != 1 || r.osc[0] != "0;title" {
		t.Fatalf("osc = %v", r.osc)
	}
}

func TestParserOSCST(t *testing.T) {
	r := feed("\x1b]0;title\x1b\\")
	if len(r.osc) != 1 || r.osc[0] != "0;title" {
		t.Fatalf("osc = %v", r.osc)
	}
	// The ST's backslash is dispatched as ESC  and ignored by terminals.
	if len(r.esc) != 1 || r.esc[0] != "\\" {
		t.Fatalf("esc = %v", r.esc)
	}
}

func TestParserDCS(t *testing.T) {
	r := feed("\x1bP$qm\x1b\\")
	if len(r.dcs) != 1 || r.dcs[0] != "$q" {
		t.Fatalf("dcs = %v", r.dcs)
	}
	if string(r.dcsPut) != "m" {
		t.Fatalf("dcs payload = %q", string(r.dcsPut))
	}
}

func TestParserUTF8Split(t *testing.T) {
	r := &record{}
	p := NewParser(r)
	// "你" is e4 bd a0, split across writes.
	p.Write([]byte{0xe4})
	p.Write([]byte{0xbd})
	if len(r.prints) != 0 {
		t.Fatalf("premature print: %v", r.prints)
	}
	p.Write([]byte{0xa0})
	if len(r.prints) != 1 || r.prints[0] != '你' {
		t.Fatalf("prints = %v", r.prints)
	}
}

func TestParserInvalidUTF8ThenEscape(t *testing.T) {
	r := &record{}
	p := NewParser(r)
	p.Write([]byte{0xe4, 0xbd}) // incomplete
	p.Write([]byte{0x1b, '[', 'H'})
	if len(r.prints) != 0 {
		t.Fatalf("prints = %v", r.prints)
	}
	if len(r.csi) != 1 || r.csi[0] != "H" {
		t.Fatalf("csi = %v", r.csi)
	}
}

func TestParserC1CSI(t *testing.T) {
	r := feed("\x9bH")
	if len(r.csi) != 1 || r.csi[0] != "H" {
		t.Fatalf("csi = %v", r.csi)
	}
}

func TestParserC1Execute(t *testing.T) {
	r := feed("\x84")
	if len(r.exec) != 1 || r.exec[0] != 0x84 {
		t.Fatalf("exec = %v", r.exec)
	}
}

func TestParserCancel(t *testing.T) {
	r := feed("\x1b[12\x18H")
	if len(r.csi) != 0 {
		t.Fatalf("csi = %v", r.csi)
	}
	// CAN aborts the CSI; the following H is ordinary text.
	if string(r.prints) != "H" {
		t.Fatalf("prints = %v", r.prints)
	}
}

func TestParserAPC(t *testing.T) {
	r := feed("\x1b_Gi=1;AAAA\x1b\\")
	if len(r.apc) != 1 || r.apc[0] != "Gi=1;AAAA" {
		t.Fatalf("apc = %v", r.apc)
	}
}

func TestParserIntermediate(t *testing.T) {
	r := feed("\x1b[?25l")
	if len(r.csi) != 1 || r.csi[0] != "?25l" {
		t.Fatalf("csi = %v", r.csi)
	}
}

func TestParserESC(t *testing.T) {
	r := feed("\x1b(0")
	if len(r.esc) != 1 || r.esc[0] != "(0" {
		t.Fatalf("esc = %v", r.esc)
	}
}
