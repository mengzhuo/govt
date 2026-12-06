// Package mode contains the read-only terminal mode state shared by the core
// and input encoders. It has no dependency on govt.
package mode

// MouseTracking is the active mouse reporting mode.
type MouseTracking uint8

const (
	MouseTrackingOff MouseTracking = iota
	MouseTrackingX10
	MouseTrackingButton
	MouseTrackingDrag
	MouseTrackingAny
)

// State is the read-only mode subset needed by input encoders.
type State struct {
	ApplicationCursor   bool
	ApplicationKeypad   bool
	BracketedPaste      bool
	FocusEvents         bool
	MouseTracking       MouseTracking
	SGRMouse            bool
	UTF8Mouse           bool
	URXVTMouse          bool
	AlternateScroll     bool
	KittyKeyboard       uint8
	ModifyOtherKeys     uint8
	BackarrowKey        bool
	IgnoreKeypadNumLock bool
	MacosOptionAsAlt    bool
}
