package govt

import "testing"

func TestParserDCSStates(t *testing.T) {
	r := feed("\x1bP1;2;3|data\x1b\\")
	if len(r.dcs) != 1 || r.dcs[0] != "1;2;3|" || string(r.dcsPut) != "data" {
		t.Fatalf("dcs = %v payload = %q", r.dcs, string(r.dcsPut))
	}

	r = feed("\x1bP1:2|data\x1b\\")
	if len(r.dcs) != 0 {
		t.Fatalf("colon DCS should be ignored: %v", r.dcs)
	}

	r = feed("\x1bP qx\x1b\\")
	if len(r.dcs) != 1 || r.dcs[0] != " q" || string(r.dcsPut) != "x" {
		t.Fatalf("intermediate DCS = %v payload = %q", r.dcs, string(r.dcsPut))
	}

	r = feed("\x90qabc\x1b\\")
	if len(r.dcs) != 1 || string(r.dcsPut) != "abc" {
		t.Fatalf("C1 DCS = %v payload = %q", r.dcs, string(r.dcsPut))
	}
}

func TestParserIgnoreStates(t *testing.T) {
	r := feed("\x1b[1?2h")
	if len(r.csi) != 0 {
		t.Fatalf("csi ignore = %v", r.csi)
	}

	r = feed("\x1b[:1m")
	if len(r.csi) != 0 {
		t.Fatalf("csi entry colon = %v", r.csi)
	}

	r = feed("\x1b!!!!!A")
	if len(r.esc) != 1 || r.esc[0] != "!!!!A" {
		t.Fatalf("intermediate overflow = %v", r.esc)
	}

	r = feed("\x1b  F")
	if len(r.esc) != 1 || r.esc[0] != "  F" {
		t.Fatalf("escape intermediate = %v", r.esc)
	}
}

func TestParserAPCStrings(t *testing.T) {
	r := feed("\x1b_abc\x1b\\")
	if len(r.apc) != 1 || r.apc[0] != "abc" {
		t.Fatalf("APC = %v", r.apc)
	}
	r = feed("\x98hello\x9c")
	if len(r.apc) != 1 || r.apc[0] != "hello" {
		t.Fatalf("SOS = %v", r.apc)
	}
	r = feed("\x1bPqdata\x1b\\")
	if len(r.dcs) != 1 || string(r.dcsPut) != "data" {
		t.Fatalf("DCS after APC = %v %q", r.dcs, string(r.dcsPut))
	}
}

func TestParserCancelAndReset(t *testing.T) {
	r := feed("\x1b]2;abc\x18y")
	if len(r.osc) != 0 {
		t.Fatalf("OSC should be aborted: %v", r.osc)
	}
	if string(r.prints) != "y" {
		t.Fatalf("prints = %q", string(r.prints))
	}

	r = &record{}
	p := NewParser(r)
	p.WriteString("\x1b[1;2")
	p.Reset()
	p.WriteString("ok")
	if len(r.csi) != 0 || string(r.prints) != "ok" {
		t.Fatalf("reset: csi=%v prints=%q", r.csi, string(r.prints))
	}

	r = feed("\x1bPqabc\x18tail")
	if string(r.dcsPut) != "abc" || string(r.prints) != "tail" {
		t.Fatalf("DCS cancel: %q %q", string(r.dcsPut), string(r.prints))
	}
}

func TestParserEightBitAndColon(t *testing.T) {
	r := feed("\x9b1;2H")
	if len(r.csi) != 1 || r.csi[0] != "1;2H" {
		t.Fatalf("C1 CSI = %v", r.csi)
	}
	r = feed("\x9d2;title\x07")
	if len(r.osc) != 1 || r.osc[0] != "2;title" {
		t.Fatalf("C1 OSC = %v", r.osc)
	}
	r = feed("\x9c")
	if len(r.exec) != 0 || len(r.prints) != 0 {
		t.Fatalf("C1 anywhere = %v", r.exec)
	}
}
