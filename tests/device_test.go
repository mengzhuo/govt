package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

// Ghostty: src/terminal/device_attributes.zig
func TestDevicePrimaryDefault(t *testing.T) {
	if got := (DAPrimary{}).Encode(); got != "\x1b[?62;22c" {
		t.Fatalf("DA1 = %q", got)
	}
}

func TestDevicePrimaryClipboard(t *testing.T) {
	got := (DAPrimary{Features: []int{22, 52}}).Encode()
	if got != "\x1b[?62;22;52c" {
		t.Fatalf("DA1 = %q", got)
	}
}

func TestDevicePrimaryMultiple(t *testing.T) {
	got := (DAPrimary{Conformance: 64, Features: []int{1, 6, 22}}).Encode()
	if got != "\x1b[?64;1;6;22c" {
		t.Fatalf("DA1 = %q", got)
	}
}

func TestDevicePrimaryNoFeatures(t *testing.T) {
	if got := (DAPrimary{Conformance: 1, Features: []int{}}).Encode(); got != "\x1b[?1c" {
		t.Fatalf("DA1 = %q", got)
	}
}

func TestDeviceSecondary(t *testing.T) {
	if got := (DASecondary{}).Encode(); got != "\x1b[>1;0;0c" {
		t.Fatalf("DA2 = %q", got)
	}
}

func TestDeviceTertiary(t *testing.T) {
	if got := (DATertiary{}).Encode(); got != "\x1bP!|00000000\x1b\\" {
		t.Fatalf("DA3 = %q", got)
	}
	if got := (DATertiary{UnitID: 0xAABBCCDD}).Encode(); got != "\x1bP!|AABBCCDD\x1b\\" {
		t.Fatalf("DA3 unit = %q", got)
	}
}

// Ghostty: src/terminal/device_status.zig
func TestDeviceColorSchemeReports(t *testing.T) {
	if got := ColorSchemeDark.Report(); got != "\x1b[?997;1n" {
		t.Fatalf("dark = %q", got)
	}
	if got := ColorSchemeLight.Report(); got != "\x1b[?997;2n" {
		t.Fatalf("light = %q", got)
	}
}

func TestDeviceVisibilityReports(t *testing.T) {
	if got := VisibilityPotentiallyVisible.Report(); got != "\x1b[?999;1n" {
		t.Fatalf("visible = %q", got)
	}
	if got := VisibilityNotVisible.Report(); got != "\x1b[?999;2n" {
		t.Fatalf("hidden = %q", got)
	}
}

func TestDeviceTerminalDefaults(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24})
	feedTerm(term, "\x1b[c")
	if got := string(term.TakeResponses()); got != "\x1b[?62;22c" {
		t.Fatalf("DA1 = %q", got)
	}
	feedTerm(term, "\x1b[>c")
	if got := string(term.TakeResponses()); got != "\x1b[>1;0;0c" {
		t.Fatalf("DA2 = %q", got)
	}
	feedTerm(term, "\x1b[=c")
	if got := string(term.TakeResponses()); got != "\x1bP!|00000000\x1b\\" {
		t.Fatalf("DA3 = %q", got)
	}
	feedTerm(term, "\x1b[?996n")
	if got := string(term.TakeResponses()); got != "\x1b[?997;1n" {
		t.Fatalf("color scheme = %q", got)
	}
	feedTerm(term, "\x1b[?998n")
	if got := string(term.TakeResponses()); got != "\x1b[?999;1n" {
		t.Fatalf("visibility = %q", got)
	}
	term.SetColorScheme(ColorSchemeLight)
	term.SetVisible(false)
	feedTerm(term, "\x1b[?996n")
	if got := string(term.TakeResponses()); got != "\x1b[?997;2n" {
		t.Fatalf("light = %q", got)
	}
	feedTerm(term, "\x1b[?998n")
	if got := string(term.TakeResponses()); got != "\x1b[?999;2n" {
		t.Fatalf("hidden = %q", got)
	}
}
