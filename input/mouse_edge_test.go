package input

import (
	"testing"

	"github.com/mengzhuo/govt/mode"
)

func TestGhosttyMouseSGRPixels(t *testing.T) {
	var last MouseCell
	got := (MouseEncoder{}).EncodeWith(MouseEvent{X: 10, Y: 20, Button: MouseLeft, Action: MousePress}, ModeState{MouseTracking: mode.MouseTrackingAny}, MouseOptions{Format: MouseFormatSGRPixels, LastCell: &last})
	if string(got) != "\x1b[<0;10;20M" {
		t.Fatalf("pixels = %q", got)
	}
	got = (MouseEncoder{}).EncodeWith(MouseEvent{X: 10, Y: 20, Button: MouseRight, Action: MouseRelease}, ModeState{MouseTracking: mode.MouseTrackingAny}, MouseOptions{Format: MouseFormatSGRPixels, LastCell: &last})
	if string(got) != "\x1b[<2;10;20m" {
		t.Fatalf("release = %q", got)
	}
}

func TestGhosttyMouseViewportBoundary(t *testing.T) {
	geom := MouseGeometry{Width: 10, Height: 10, CellWidth: 2, CellHeight: 2}
	got := (MouseEncoder{}).EncodeWith(MouseEvent{X: 10, Y: 10, Button: MouseLeft, Action: MousePress}, ModeState{MouseTracking: mode.MouseTrackingAny}, MouseOptions{Format: MouseFormatSGR, Geometry: geom})
	if string(got) != "\x1b[<0;5;5M" {
		t.Fatalf("boundary = %q", got)
	}
}

func TestGhosttyMouseOutsideNoButton(t *testing.T) {
	got := (MouseEncoder{}).EncodeWith(MouseEvent{X: -1, Y: -1, Button: MouseLeft, Action: MouseMotion}, ModeState{MouseTracking: mode.MouseTrackingAny}, MouseOptions{Format: MouseFormatSGR, AnyButtonPressed: false})
	if len(got) != 0 {
		t.Fatalf("outside = %q", got)
	}
}

func TestGhosttyMouseOutsidePressed(t *testing.T) {
	got := (MouseEncoder{}).EncodeWith(MouseEvent{X: -1, Y: -1, Button: MouseLeft, Action: MouseMotion}, ModeState{MouseTracking: mode.MouseTrackingAny}, MouseOptions{Format: MouseFormatSGR, AnyButtonPressed: true})
	if string(got) != "\x1b[<32;1;1M" {
		t.Fatalf("pressed = %q", got)
	}
}

func TestGhosttyMouseMotionDedup(t *testing.T) {
	var last MouseCell
	ev := MouseEvent{X: 5, Y: 6, Button: MouseLeft, Action: MouseMotion}
	modes := ModeState{MouseTracking: mode.MouseTrackingAny}
	if got := (MouseEncoder{}).EncodeWith(ev, modes, MouseOptions{Format: MouseFormatSGR, LastCell: &last}); len(got) == 0 {
		t.Fatal("first motion dropped")
	}
	if got := (MouseEncoder{}).EncodeWith(ev, modes, MouseOptions{Format: MouseFormatSGR, LastCell: &last}); len(got) != 0 {
		t.Fatalf("duplicate = %q", got)
	}
	if got := (MouseEncoder{}).EncodeWith(ev, modes, MouseOptions{Format: MouseFormatSGRPixels, LastCell: &last}); len(got) == 0 {
		t.Fatal("pixel motion deduped")
	}
}
