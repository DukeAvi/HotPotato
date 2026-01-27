package scheduler

import (
	"hotpotato/internal/backend"
	"math/rand/v2"
	"net/http"
)

type least struct{}

func (least) Pick(pool []*backend.Backend, _ *http.Request) *backend.Backend {
	if len(pool) == 0 {
		return nil
	}
	start := rand.IntN(len(pool))
	best := pool[start]
	for i := 1; i < len(pool); i++ {
		b := pool[(start+i)%len(pool)]
		if b.Active.Load() < best.Active.Load() {
			best = b
		}
	}
	return best
}
