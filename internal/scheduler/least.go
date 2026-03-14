package scheduler

import (
	"github.com/dukeavi/hotpotato/internal/backend"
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

type two struct{}

func (two) Pick(pool []*backend.Backend, _ *http.Request) *backend.Backend {
	switch len(pool) {
	case 0:
		return nil
	case 1:
		return pool[0]
	}
	i := rand.IntN(len(pool))
	j := (i + 1 + rand.IntN(len(pool)-1)) % len(pool)
	if pool[j].Active.Load() < pool[i].Active.Load() {
		return pool[j]
	}
	return pool[i]
}
