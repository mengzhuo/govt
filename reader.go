package govt

// HistoryReader is the read-only history surface used by search and selection.
type HistoryReader interface {
	HistoryLen() int
	HistoryRow(row int) RowView
	RowID(row int) uint64
	Revision() uint64
}

// SnapshotSource is the read-only surface used by render.Capture.
type SnapshotSource interface {
	HistoryReader
	Size() (cols, rows int)
	Viewport() Viewport
	Cursor() Cursor
	Title() string
	PaletteSnapshot() Palette
	DefaultForeground() Color
	DefaultBackground() Color
	CursorColor() Color
	Hyperlinks() map[uint32]string
}
