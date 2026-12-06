package govt

// Tabstops stores tab stops for a fixed number of columns.
type Tabstops struct {
	cols       int
	stops      []bool
	allocFails func() bool
}

// NewTabstops creates a tabstop set and resets it to interval columns.
func NewTabstops(cols, interval int) *Tabstops {
	t := &Tabstops{}
	t.Resize(cols)
	t.Reset(interval)
	return t
}

// Cols returns the managed column count.
func (t *Tabstops) Cols() int { return t.cols }

// Capacity returns the managed column count.
func (t *Tabstops) Capacity() int { return t.cols }

// Get reports whether col has a tab stop.
func (t *Tabstops) Get(col int) bool {
	if t == nil || col < 0 || col >= len(t.stops) {
		return false
	}
	return t.stops[col]
}

// Set adds a tab stop at col.
func (t *Tabstops) Set(col int) {
	if t == nil || col < 0 {
		return
	}
	if col >= len(t.stops) {
		stops := make([]bool, col+1)
		copy(stops, t.stops)
		t.stops = stops
	}
	t.stops[col] = true
}

// Unset removes a tab stop at col.
func (t *Tabstops) Unset(col int) {
	if t == nil || col < 0 || col >= len(t.stops) {
		return
	}
	t.stops[col] = false
}

// Clear removes every tab stop.
func (t *Tabstops) Clear() {
	if t == nil {
		return
	}
	clear(t.stops)
}

// Reset clears all stops and installs stops every interval columns.
func (t *Tabstops) Reset(interval int) {
	if t == nil {
		return
	}
	t.Clear()
	if interval <= 0 || t.cols <= 1 {
		return
	}
	for i := interval; i < t.cols-1; i += interval {
		t.Set(i)
	}
}

// Resize changes the managed column count, preserving existing stops.
// SetAllocFailure installs a test hook that simulates allocation failure.
func (t *Tabstops) SetAllocFailure(f func() bool) { t.allocFails = f }

func (t *Tabstops) Resize(cols int) {
	if t == nil {
		return
	}
	if t.allocFails != nil && t.allocFails() {
		return
	}
	if cols < 0 {
		cols = 0
	}
	if cols == len(t.stops) {
		t.cols = cols
		return
	}
	stops := make([]bool, cols)
	copy(stops, t.stops)
	t.stops = stops
	t.cols = cols
}

// Count returns the number of tab stops.
func (t *Tabstops) Count() int {
	if t == nil {
		return 0
	}
	n := 0
	for _, set := range t.stops {
		if set {
			n++
		}
	}
	return n
}
