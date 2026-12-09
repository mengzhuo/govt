package input

import (
	"testing"

	"github.com/mengzhuo/govt/mode"
)

func TestGhosttyMouseShouldReport(t *testing.T) {
	actions := []MouseAction{MousePress, MouseRelease, MouseMotion}
	for _, a := range actions {
		if mouseShouldReport(MouseEvent{Button: MouseLeft, Action: a}, ModeState{}) {
			t.Fatalf("none reported %v", a)
		}
	}

	// X10: left/middle/right press only.
	for _, b := range []MouseButton{MouseLeft, MouseMiddle, MouseRight} {
		if !mouseShouldReport(MouseEvent{Button: b, Action: MousePress}, ModeState{MouseTracking: mode.MouseTrackingX10}) {
			t.Fatalf("x10 missed %v", b)
		}
	}
	if mouseShouldReport(MouseEvent{Button: MouseLeft, Action: MouseRelease}, ModeState{MouseTracking: mode.MouseTrackingX10}) {
		t.Fatal("x10 release")
	}
	if mouseShouldReport(MouseEvent{Button: MouseLeft, Action: MouseMotion}, ModeState{MouseTracking: mode.MouseTrackingX10}) {
		t.Fatal("x10 motion")
	}
	if mouseShouldReport(MouseEvent{Button: MouseFour, Action: MousePress}, ModeState{MouseTracking: mode.MouseTrackingX10}) {
		t.Fatal("x10 button four")
	}
	if mouseShouldReport(MouseEvent{Button: MouseNone, Action: MousePress}, ModeState{MouseTracking: mode.MouseTrackingX10}) {
		t.Fatal("x10 null")
	}

	// Normal reports press/release, not motion.
	normal := ModeState{MouseTracking: mode.MouseTrackingButton}
	if !mouseShouldReport(MouseEvent{Button: MouseLeft, Action: MousePress}, normal) || !mouseShouldReport(MouseEvent{Button: MouseLeft, Action: MouseRelease}, normal) {
		t.Fatal("normal press/release")
	}
	if mouseShouldReport(MouseEvent{Button: MouseLeft, Action: MouseMotion}, normal) {
		t.Fatal("normal motion")
	}

	// Drag/button mode requires a button.
	drag := ModeState{MouseTracking: mode.MouseTrackingDrag}
	for _, a := range actions {
		if !mouseShouldReport(MouseEvent{Button: MouseLeft, Action: a}, drag) {
			t.Fatalf("drag missed %v", a)
		}
		if mouseShouldReport(MouseEvent{Button: MouseNone, Action: a}, drag) {
			t.Fatalf("drag none %v", a)
		}
	}

	// Any reports everything.
	any := ModeState{MouseTracking: mode.MouseTrackingAny}
	if !mouseShouldReport(MouseEvent{Button: MouseNone, Action: MouseMotion}, any) {
		t.Fatal("any motion none")
	}
}

func TestGhosttyMouseX10PressLeft(t *testing.T) {
	got := (MouseEncoder{}).Encode(MouseEvent{X: 0, Y: 0, Button: MouseLeft, Action: MousePress, Mods: ModShift | ModAlt | ModCtrl}, ModeState{MouseTracking: mode.MouseTrackingX10})
	want := []byte{0x1b, '[', 'M', 32, 33, 33}
	if string(got) != string(want) {
		t.Fatalf("x10 = %q", got)
	}
	if got := (MouseEncoder{}).Encode(MouseEvent{Button: MouseLeft, Action: MouseRelease}, ModeState{MouseTracking: mode.MouseTrackingX10}); got != nil {
		t.Fatalf("x10 release = %q", got)
	}
}

func TestGhosttyMouseNormal(t *testing.T) {
	normal := ModeState{MouseTracking: mode.MouseTrackingButton, SGRMouse: true}
	if got := (MouseEncoder{}).Encode(MouseEvent{Button: MouseLeft, Action: MouseMotion}, normal); got != nil {
		t.Fatalf("normal motion = %q", got)
	}
	drag := ModeState{MouseTracking: mode.MouseTrackingDrag, SGRMouse: true}
	if got := (MouseEncoder{}).Encode(MouseEvent{Button: MouseNone, Action: MouseMotion}, drag); got != nil {
		t.Fatalf("drag none = %q", got)
	}
}

func TestGhosttyMouseSGR(t *testing.T) {
	enc := MouseEncoder{}
	if got := string(enc.Encode(MouseEvent{X: 4, Y: 5, Button: MouseRight, Action: MouseRelease}, ModeState{MouseTracking: mode.MouseTrackingAny, SGRMouse: true})); got != "\x1b[<2;5;6m" {
		t.Fatalf("sgr release = %q", got)
	}
	if got := string(enc.Encode(MouseEvent{X: 1, Y: 2, Button: MouseNone, Action: MouseMotion}, ModeState{MouseTracking: mode.MouseTrackingAny, SGRMouse: true})); got != "\x1b[<35;2;3M" {
		t.Fatalf("sgr motion = %q", got)
	}
}

func TestGhosttyMouseURXVT(t *testing.T) {
	enc := MouseEncoder{}
	if got := string(enc.Encode(MouseEvent{X: 2, Y: 3, Button: MouseLeft, Action: MousePress, Mods: ModShift | ModAlt | ModCtrl}, ModeState{MouseTracking: mode.MouseTrackingAny, URXVTMouse: true})); got != "\x1b[60;3;4M" {
		t.Fatalf("urxvt = %q", got)
	}
	if got := string(enc.Encode(MouseEvent{X: 2, Y: 3, Button: MouseRight, Action: MouseRelease}, ModeState{MouseTracking: mode.MouseTrackingAny, URXVTMouse: true})); got != "\x1b[35;3;4M" {
		t.Fatalf("urxvt release = %q", got)
	}
}

func TestGhosttyMouseUTF8(t *testing.T) {
	enc := MouseEncoder{}
	got := enc.Encode(MouseEvent{X: 300, Y: 400, Button: MouseLeft, Action: MousePress}, ModeState{MouseTracking: mode.MouseTrackingAny, UTF8Mouse: true})
	want := "\x1b[M" + string(rune(32)) + string(rune(333)) + string(rune(433))
	if string(got) != want {
		t.Fatalf("utf8 = %q", got)
	}
	if got := string(enc.Encode(MouseEvent{X: 2, Y: 3, Button: MouseEight, Action: MousePress}, ModeState{MouseTracking: mode.MouseTrackingAny, UTF8Mouse: true})); got != "\x1b[M\u00a0#$" {
		t.Fatalf("utf8 extended = %q", got)
	}
}

func TestGhosttyMouseX10Limit(t *testing.T) {
	if got := (MouseEncoder{}).Encode(MouseEvent{X: 223, Button: MouseLeft, Action: MousePress}, ModeState{MouseTracking: mode.MouseTrackingX10}); got != nil {
		t.Fatalf("x10 limit = %q", got)
	}
}

func TestGhosttyMouseWheel(t *testing.T) {
	for _, tc := range []struct {
		b    MouseButton
		code int
	}{
		{MouseFour, 64}, {MouseFive, 65}, {MouseSix, 66}, {MouseSeven, 67},
	} {
		got := string((MouseEncoder{}).Encode(MouseEvent{Button: tc.b, Action: MousePress}, ModeState{MouseTracking: mode.MouseTrackingAny, SGRMouse: true}))
		want := "\x1b[<" + itoa(tc.code) + ";1;1M"
		if got != want {
			t.Fatalf("wheel %v = %q, want %q", tc.b, got, want)
		}
	}
}

func TestGhosttyMouseUnsupported(t *testing.T) {
	if got := (MouseEncoder{}).Encode(MouseEvent{X: 1, Y: 1, Button: MouseButton(99), Action: MousePress}, ModeState{MouseTracking: mode.MouseTrackingAny, SGRMouse: true}); got != nil {
		t.Fatalf("unsupported = %q", got)
	}
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}
