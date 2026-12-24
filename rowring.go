package govt

import (
	"sync"

	"github.com/mengzhuo/govt/internal/historylog"
)

// rowRingCacheSize bounds the number of decoded rows retained by a ring.
// Decoded rows evicted from this cache are left intact for existing borrowers.
const rowRingCacheSize = 32

// rowRing is a fixed-capacity FIFO of rows encoded in a history log. Only a
// bounded set of rows is materialized as dense cells. buf is the decode cache;
// its length is bounded by rowRingCacheSize and is independent of the ring
// limit.
type rowRing struct {
	log       historylog.Log
	buf       []Row
	cacheKeys []uint64
	cacheMu   sync.Mutex // protects buf/cacheKeys on read cache fills
	codec     historyRowCodec
	base      uint64
	n         int
	limit     int
}

func (r *rowRing) Len() int { return r.n }

func rowRingCacheLen(limit int) int { return min(limit, rowRingCacheSize) }

func (r *rowRing) cacheSlot(key uint64) int {
	return int((key - 1) % uint64(len(r.buf)))
}

func (r *rowRing) cached(key uint64) (Row, bool) {
	if len(r.buf) == 0 {
		return Row{}, false
	}
	slot := r.cacheSlot(key)
	if r.cacheKeys[slot] != key {
		return Row{}, false
	}
	return r.buf[slot], true
}

func (r *rowRing) invalidate(key uint64) {
	if len(r.buf) == 0 {
		return
	}
	slot := r.cacheSlot(key)
	if r.cacheKeys[slot] == key {
		r.cacheKeys[slot] = 0
		r.buf[slot] = Row{}
	}
}

func (r *rowRing) clearCache() {
	clear(r.buf)
	clear(r.cacheKeys)
}

// metaAt returns the stored metadata for logical row i without decoding it.
func (r *rowRing) metaAt(i int) historylog.Meta {
	if i < 0 || i >= r.n {
		return historylog.Meta{}
	}
	return r.log.LineMeta(i)
}

func (r *rowRing) At(i int) Row {
	if i < 0 || i >= r.n {
		return Row{}
	}
	key := r.base + uint64(i)
	r.cacheMu.Lock()
	defer r.cacheMu.Unlock()
	if row, ok := r.cached(key); ok {
		return row
	}
	row := decodeHistoryRow(&r.log, i)
	slot := r.cacheSlot(key)
	r.buf[slot] = row
	r.cacheKeys[slot] = key
	return row
}

func (r *rowRing) Set(i int, row Row) {
	if i < 0 || i >= r.n {
		return
	}
	if err := r.codec.replace(&r.log, i, row); err != nil {
		panic("govt: cannot replace encoded history row: " + err.Error())
	}
	r.invalidate(r.base + uint64(i))
}

func (r *rowRing) Clear() {
	r.log.Release()
	r.buf = nil
	r.cacheKeys = nil
	r.codec = historyRowCodec{}
	r.base, r.n, r.limit = 0, 0, 0
}

// Reset drops all rows but keeps the log and bounded cache capacity, so a
// later refill does not allocate their backing storage again.
func (r *rowRing) Reset() {
	r.log.TruncateLines(0)
	r.clearCache()
	r.base, r.n = 0, 0
}

func (r *rowRing) setLimit(limit int) {
	if limit <= 0 {
		r.Clear()
		return
	}
	cacheLen := rowRingCacheLen(limit)
	if r.limit == limit && len(r.buf) == cacheLen {
		return
	}
	keep := min(r.n, limit)
	dropped := max(r.n-keep, 0)
	if dropped != 0 {
		r.log.TrimBeforeLine(dropped)
		r.base += uint64(dropped)
	}
	r.buf = make([]Row, cacheLen)
	r.cacheKeys = make([]uint64, cacheLen)
	r.n = keep
	r.limit = limit
	if r.n == 0 {
		r.base = 0
	}
}

// Push appends row, evicting the oldest row when the limit is reached. The
// original cells are encoded and may be reclaimed immediately. This private
// API returns evicted metadata with Cells == nil: its sole production caller
// only recycles Cells, and decoding solely for recycling would allocate a
// dense row on every full-ring push. Evicted Cells are not guaranteed non-nil.
func (r *rowRing) Push(row Row, limit int) (Row, bool) {
	if limit != r.limit {
		r.setLimit(limit)
	}
	if limit <= 0 {
		return Row{}, false
	}
	var evictedRow Row
	evicted := r.n == limit
	if evicted {
		evictedRow = rowFromHistoryMeta(r.log.LineMeta(0), nil)
		r.invalidate(r.base)
		r.log.TrimBeforeLine(1)
		r.base++
		r.n--
	}
	if r.n == 0 {
		r.base = 1
	}
	if err := r.codec.append(&r.log, row); err != nil {
		panic("govt: cannot encode history row: " + err.Error())
	}
	r.n++
	return evictedRow, evicted
}

// DropFront removes row 0 without decoding it.
func (r *rowRing) DropFront() bool {
	if r.n == 0 {
		return false
	}
	r.invalidate(r.base)
	r.log.TrimBeforeLine(1)
	r.base++
	r.n--
	if r.n == 0 {
		r.base = 0
	}
	return true
}

func (r *rowRing) PopFront() (Row, bool) {
	if r.n == 0 {
		return Row{}, false
	}
	row := r.At(0)
	r.invalidate(r.base)
	r.log.TrimBeforeLine(1)
	r.base++
	r.n--
	if r.n == 0 {
		r.base = 0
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
	if drop == nil {
		r.clearCache()
	} else {
		for i := n; i < r.n; i++ {
			row := r.At(i)
			r.invalidate(r.base + uint64(i))
			drop(row)
		}
	}
	r.log.TruncateLines(n)
	r.n = n
	if r.n == 0 {
		r.base = 0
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
	if drop == nil {
		r.clearCache()
	} else {
		for i := range start {
			row := r.At(i)
			r.invalidate(r.base + uint64(i))
			drop(row)
		}
	}
	r.log.TrimBeforeLine(start)
	r.base += uint64(start)
	r.n = n
	if r.n == 0 {
		r.base = 0
	}
}

// SetRows replaces the contents with rows in logical order. The ring keeps
// the configured cache and log capacities for subsequent refills.
func (r *rowRing) SetRows(rows []Row, limit int) {
	if limit < len(rows) {
		limit = len(rows)
	}
	if limit == 0 {
		r.Clear()
		return
	}
	cacheLen := rowRingCacheLen(limit)
	if r.limit != limit || len(r.buf) != cacheLen {
		r.buf = make([]Row, cacheLen)
		r.cacheKeys = make([]uint64, cacheLen)
	}
	r.log.TruncateLines(0)
	r.clearCache()
	r.base, r.n, r.limit = 0, 0, limit
	for _, row := range rows {
		if r.n == 0 {
			r.base = 1
		}
		if err := r.codec.append(&r.log, row); err != nil {
			panic("govt: cannot encode history row: " + err.Error())
		}
		r.n++
	}
}
