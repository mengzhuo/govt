package govt_test

import . "github.com/mengzhuo/govt"

import (
	"strings"
	"testing"
)

func dcsResponses(seq string) string {
	term := New(Options{Cols: 80, Rows: 24})
	term.WriteString(seq)
	return string(term.TakeResponses())
}

// Ghostty: "unknown DCS command"
func TestDCSUnknown(t *testing.T) {
	if got := dcsResponses("\x1bPAdata\x1b\\"); got != "" {
		t.Fatalf("response = %q", got)
	}
}

// Ghostty: "XTGETTCAP command"
func TestDCSXTGETTCAP(t *testing.T) {
	if got := dcsResponses("\x1bP+q536D756C78\x1b\\"); got != "\x1bP1+r536D756C78=31\x1b\\" {
		t.Fatalf("response = %q", got)
	}
}

// Ghostty: "XTGETTCAP mixed case"
func TestDCSXTGETTCAPMixedCase(t *testing.T) {
	if got := dcsResponses("\x1bP+q536d756C78\x1b\\"); !strings.Contains(got, "536D756C78") {
		t.Fatalf("response = %q", got)
	}
}

// Ghostty: "XTGETTCAP command multiple keys"
func TestDCSXTGETTCAPMultiple(t *testing.T) {
	got := dcsResponses("\x1bP+q536D756C78;536D756C78\x1b\\")
	if strings.Count(got, "536D756C78") != 2 {
		t.Fatalf("response = %q", got)
	}
}

// Ghostty: "XTGETTCAP command invalid data"
func TestDCSXTGETTCAPInvalid(t *testing.T) {
	got := dcsResponses("\x1bP+qwho;536D756C78\x1b\\")
	if !strings.Contains(got, "WHO") || !strings.Contains(got, "536D756C78") {
		t.Fatalf("response = %q", got)
	}
}

// Ghostty: "DECRQSS command"
func TestDCSDECRQSS(t *testing.T) {
	if got := dcsResponses("\x1bP$qm\x1b\\"); got != "\x1bP1$r0m\x1b\\" {
		t.Fatalf("response = %q", got)
	}
}

// Ghostty: "DECRQSS invalid command"
func TestDCSDECRQSSInvalid(t *testing.T) {
	if got := dcsResponses("\x1bP$qz\x1b\\"); got != "\x1bP0$r\x1b\\" {
		t.Fatalf("response = %q", got)
	}
}

// Ghostty: "DECRQSS response encoding"
func TestDCSDECRQSSEncoding(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24})
	check := func(request, want string) {
		t.Helper()
		term.WriteString(request)
		if got := string(term.TakeResponses()); got != want {
			t.Fatalf("%q: got %q want %q", request, got, want)
		}
	}
	check("\x1bP$qm\x1b\\", "\x1bP1$r0m\x1b\\")
	term.WriteString("\x1b[1m\x1b[4:3m")
	check("\x1bP$qm\x1b\\", "\x1bP1$r0;1;4:3m\x1b\\")
	term.WriteString("\x1b[4 q")
	check("\x1bP$q q\x1b\\", "\x1bP1$r4 q\x1b\\")
	term.WriteString("\x1b[5;20r")
	check("\x1bP$qr\x1b\\", "\x1bP1$r5;20r\x1b\\")
	check("\x1bP$qs\x1b\\", "\x1bP0$r\x1b\\")
	term.WriteString("\x1b[?69h\x1b[3;70s")
	check("\x1bP$qs\x1b\\", "\x1bP1$r3;70s\x1b\\")
}

// Ghostty: "DECRQSS largest response fits fixed buffer"
func TestDCSDECRQSSMaximum(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24})
	term.WriteString("\x1b[1;2;3;4:5;53;5;7;8;9;38:2::255:255:255;48:2::255:255:255m")
	term.WriteString("\x1bP$qm\x1b\\")
	want := "\x1bP1$r0;1;2;3;4:5;53;5;7;8;9;38:2::255:255:255;48:2::255:255:255m\x1b\\"
	if got := string(term.TakeResponses()); got != want {
		t.Fatalf("response = %q", got)
	}
}

// Ghostty: "tmux enter and implicit exit" is gated by the tmux_control_mode
// build option, which govt does not enable. Skip it while preserving the case.
func TestDCSTmux(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.WriteString("\x1bP1000p%begin\x1b\\")
	if got := string(term.TakeResponses()); got != "" {
		t.Fatalf("response = %q", got)
	}
	if got := viewportText(term); got != "" {
		t.Fatalf("text = %q", got)
	}
}
