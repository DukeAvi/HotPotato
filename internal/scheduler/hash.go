package scheduler

import (
	"crypto/sha256"
	"encoding/binary"
	"github.com/dukeavi/hotpotato/internal/backend"
	"net"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"sync/atomic"
)

type point struct {
	key uint64
	b   *backend.Backend
}
type ring struct {
	pool   []*backend.Backend
	points []point
}
type consistent struct{ last atomic.Pointer[ring] }

func hash(key string) uint64 {
	sum := sha256.Sum256([]byte(key))
	return binary.BigEndian.Uint64(sum[:8])
}
func (s *consistent) Pick(pool []*backend.Backend, r *http.Request) *backend.Backend {
	if len(pool) == 0 {
		return nil
	}
	ring := s.last.Load()
	// Reuse the ring while the same peers remain eligible.
	if ring == nil || !slices.Equal(pool, ring.pool) {
		ring = buildRing(pool)
		s.last.Store(ring)
	}
	key := r.Header.Get("X-Hash-Key")
	if key == "" {
		key, _, _ = net.SplitHostPort(r.RemoteAddr)
		if key == "" {
			key = r.RemoteAddr
		}
	}
	h := hash(key)
	i := sort.Search(len(ring.points), func(i int) bool { return ring.points[i].key >= h })
	return ring.points[i%len(ring.points)].b
}
func buildRing(pool []*backend.Backend) *ring {
	r := &ring{pool: slices.Clone(pool)}
	for _, b := range pool {
		for i := 0; i < 128; i++ {
			r.points = append(r.points, point{hash(b.URL.String() + "#" + strconv.Itoa(i)), b})
		}
	}
	sort.Slice(r.points, func(i, j int) bool { return r.points[i].key < r.points[j].key })
	return r
}
