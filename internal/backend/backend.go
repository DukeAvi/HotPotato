package backend

import (
	"math/rand/v2"
	"net/url"
	"sync/atomic"
	"time"
)

type Backend struct {
	URL       *url.URL
	Weight    int
	Active    atomic.Int64
	Attempts  atomic.Uint64
	Down      atomic.Bool
	recovered atomic.Int64
}

func (b *Backend) Health(ok bool) {
	if !ok {
		b.Down.Store(true)
		return
	}
	if b.Down.Load() {
		b.recovered.Store(time.Now().UnixNano())
		b.Down.Store(false)
	}
}
func (b *Backend) Ready(window time.Duration) bool {
	start := b.recovered.Load()
	if start == 0 || window <= 0 {
		return true
	}
	elapsed := time.Now().UnixNano() - start
	// Gradually admit traffic so a recovering peer has time to warm up.
	return elapsed >= int64(window) || rand.Int64N(int64(window)) < elapsed
}
