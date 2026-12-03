package govt

// CursorStyle is the shape of the cursor, set by DECSCUSR (CSI Ps SP q).
type CursorStyle uint8

const (
	CursorBlock CursorStyle = iota
	CursorBlockHollow
	CursorBar
	CursorUnderline
	CursorDoubleUnderline
)

// Cursor is the screen cursor state.
type Cursor struct {
	// X and Y are zero-based cell coordinates.
	X, Y int

	Style   CursorStyle
	Blink   bool
	Visible bool

	// PendingWrap is set after a character was written in the last column.
	// The next printable character wraps to the following line first.
	PendingWrap bool

	// Semantic is the current semantic prompt content state.
	Semantic SemanticContent
	// Protected is the DECSCA protection state for newly printed cells.
	Protected bool
}

type savedCursor struct {
	X, Y        int
	Style       Style
	Charsets    [4]Charset
	GL          int
	Origin      bool
	PendingWrap bool
	Protected   bool
	Visible     bool
	Valid       bool
}
