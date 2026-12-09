package input

// MouseFormat selects the mouse coordinate encoding.
type MouseFormat uint8

const (
	MouseFormatDefault MouseFormat = iota
	MouseFormatLegacy
	MouseFormatSGR
	MouseFormatSGRPixels
)

// MouseGeometry describes the renderer viewport for pixel-to-cell mapping.
type MouseGeometry struct {
	Width, Height           int
	CellWidth, CellHeight   int
	PaddingLeft, PaddingTop int
}

// MouseCell is a cell coordinate remembered for motion deduplication.
type MouseCell struct {
	X, Y  int
	Valid bool
}

// MouseOptions carries renderer and state information beyond the terminal modes.
type MouseOptions struct {
	LastCell         *MouseCell
	Geometry         MouseGeometry
	Format           MouseFormat
	AnyButtonPressed bool
}

func (g MouseGeometry) cell(ev MouseEvent) (int, int, bool) {
	if g.Width <= 0 || g.Height <= 0 || g.CellWidth <= 0 || g.CellHeight <= 0 {
		return ev.X, ev.Y, ev.X >= 0 && ev.Y >= 0
	}
	x := (ev.X - g.PaddingLeft) / g.CellWidth
	y := (ev.Y - g.PaddingTop) / g.CellHeight
	cols := g.Width / g.CellWidth
	rows := g.Height / g.CellHeight
	inside := x >= 0 && y >= 0 && x < cols && y < rows
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if cols > 0 && x >= cols {
		x = cols - 1
	}
	if rows > 0 && y >= rows {
		y = rows - 1
	}
	return x, y, inside
}
