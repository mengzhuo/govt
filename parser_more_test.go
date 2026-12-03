package govt

import "testing"

func TestParserSplitEscape(t *testing.T) {
	r := &record{}
	p := NewParser(r)
	p.WriteString("\x1b")
	p.WriteString("[1;2H")
	if len(r.csi) != 1 || r.csi[0] != "1;2H" {
		t.Fatalf("csi = %v", r.csi)
	}
}

func TestParserInvalidBytes(t *testing.T) {
	r := &record{}
	p := NewParser(r)
	p.Write([]byte{0xff, 0xc0, 0xaf, 0x80})
	// 0x80 is a C1 control; the other invalid bytes are dropped.
	if len(r.exec) != 1 || r.exec[0] != 0x80 {
		t.Fatalf("exec = %v", r.exec)
	}
	if len(r.prints) != 0 {
		t.Fatalf("prints = %v", r.prints)
	}
}

func TestParserOSCSplit(t *testing.T) {
	r := &record{}
	p := NewParser(r)
	p.WriteString("\x1b]2;he")
	p.WriteString("llo\x07")
	if len(r.osc) != 1 || r.osc[0] != "2;hello" {
		t.Fatalf("osc = %v", r.osc)
	}
}

func TestParserDCSBinary(t *testing.T) {
	r := &record{}
	p := NewParser(r)
	p.WriteString("\x1bPq")
	p.Write([]byte{0x80, 0x9c, 0xff})
	p.WriteString("\x1b\\")
	if len(r.dcsPut) != 3 {
		t.Fatalf("payload = %v", r.dcsPut)
	}
}

func TestParserParamOverflow(t *testing.T) {
	r := feed("\x1b[99999999999999999999;2H")
	if len(r.csi) != 1 || r.csi[0] != "65535;2H" {
		t.Fatalf("csi = %v", r.csi)
	}
}

func TestParserTooManyParams(t *testing.T) {
	r := feed("\x1b[?1;2;3;4;5;6;7;8;9;10;11;12;13;14;15;16;17;18;19;20;21;22;23;24;25;26m")
	if len(r.csi) != 0 {
		t.Fatalf("overflow dispatched csi = %v", r.csi)
	}
}
func TestParserLeadThenEscape(t *testing.T) {
	r := &record{}
	p := NewParser(r)
	p.Write([]byte{0xe4}) // first byte of a three-byte character
	p.WriteString("\x1b[H")
	if len(r.csi) != 1 || r.csi[0] != "H" {
		t.Fatalf("csi = %v", r.csi)
	}
	if len(r.prints) != 0 {
		t.Fatalf("prints = %v", r.prints)
	}
}

func TestParserEmojiSplit(t *testing.T) {
	r := &record{}
	p := NewParser(r)
	p.Write([]byte{0xf0, 0x9f})
	p.Write([]byte{0x98, 0x80})
	if len(r.prints) != 1 || r.prints[0] != '\U0001F600' {
		t.Fatalf("prints = %v", r.prints)
	}
}
