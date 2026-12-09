package govt

// rowRing is a fixed-capacity FIFO of rows. It avoids shifting and reallocating
// the whole scrollback when the oldest row is evicted.
type rowRing struct {
	buf   []Row
	head  int
	n     int
	limit int
}

func (r *rowRing) Len() int { return r.n }

func (r *rowRing) index(i int) int {
	pos := r.head + i
	if pos >= len(r.buf) {
		pos -= len(r.buf)
	}
	return pos
}

func (r *rowRing) At(i int) Row {
	if i < 0 || i >= r.n {
		return Row{}
	}
	return r.buf[r.index(i)]
}

func (r *rowRing) Set(i int, row Row) {
	if i < 0 || i >= r.n {
		return
	}
	r.buf[r.index(i)] = row
}

func (r *rowRing) Clear() {
	r.buf = nil
	r.head, r.n, r.limit = 0, 0, 0
}

// Reset drops all rows but keeps the backing buffer and limit, so a later
// refill does not allocate the ring again.
func (r *rowRing) Reset() {
	for i := 0; i < r.n; i++ {
		r.buf[r.index(i)] = Row{}
	}
	r.head, r.n = 0, 0
}

func (r *rowRing) setLimit(limit int) {
	if limit <= 0 {
		r.Clear()
		return
	}
	if r.limit == limit && len(r.buf) == limit {
		return
	}
	keep := r.n
	if keep > limit {
		keep = limit
	}
	buf := make([]Row, limit)
	start := r.n - keep
	for i := 0; i < keep; i++ {
		buf[i] = r.At(start + i)
	}
	r.buf = buf
	r.head = 0
	r.n = keep
	r.limit = limit
}

// Push appends row, evicting the oldest row when the limit is reached.
// It returns the evicted row and whether an eviction happened.
func (r *rowRing) Push(row Row, limit int) (Row, bool) {
	if limit != r.limit || len(r.buf) != limit {
		r.setLimit(limit)
	}
	if limit <= 0 {
		return Row{}, false
	}
	if r.n == limit {
		ev := r.buf[r.head]
		r.buf[r.head] = row
		r.head++
		if r.head == len(r.buf) {
			r.head = 0
		}
		return ev, true
	}
	r.buf[r.index(r.n)] = row
	r.n++
	return Row{}, false
}

func (r *rowRing) PopFront() (Row, bool) {
	if r.n == 0 {
		return Row{}, false
	}
	row := r.buf[r.head]
	r.buf[r.head] = Row{}
	r.head++
	if r.head == len(r.buf) {
		r.head = 0
	}
	r.n--
	if r.n == 0 {
		r.head = 0
	}
	return row, true
}

func (r *rowRing) Truncate(n int, drop func(Row)) {
	if n < 0 {
		n = 0
	}
	if n >= r.n {
		return
	}
	for i := n; i < r.n; i++ {
		row := r.buf[r.index(i)]
		r.buf[r.index(i)] = Row{}
		if drop != nil {
			drop(row)
		}
	}
	r.n = n
	if r.n == 0 {
		r.head = 0
	}
}

// KeepLast keeps only the newest n rows.
func (r *rowRing) KeepLast(n int, drop func(Row)) {
	if n < 0 {
		n = 0
	}
	if n >= r.n {
		return
	}
	start := r.n - n
	for i := 0; i < start; i++ {
		row := r.buf[r.index(i)]
		r.buf[r.index(i)] = Row{}
		if drop != nil {
			drop(row)
		}
	}
	r.head = r.index(start)
	r.n = n
	if r.n == 0 {
		r.head = 0
	}
}

// SetRows replaces the contents with rows in logical order. The ring keeps
// at least limit slots, so a reflow does not shrink the configured capacity
// and force the next push to allocate again.
func (r *rowRing) SetRows(rows []Row, limit int) {
	if limit < len(rows) {
		limit = len(rows)
	}
	if limit == 0 {
		r.Clear()
		return
	}
	if cap(r.buf) < limit {
		r.buf = make([]Row, limit)
	} else {
		oldN, oldHead := r.n, r.head
		for i := 0; i < oldN; i++ {
			p := oldHead + i
			if p >= len(r.buf) {
				p -= len(r.buf)
			}
			r.buf[p] = Row{}
		}
		r.buf = r.buf[:limit]
	}
	copy(r.buf, rows)
	r.head = 0
	r.n = len(rows)
	r.limit = limit
}
