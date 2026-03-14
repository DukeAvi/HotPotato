package scheduler

import (
	"github.com/dukeavi/hotpotato/internal/backend"
	"math/rand/v2"
	"net/http"
	"sync"
)

type random struct{}

func (random) Pick(pool []*backend.Backend, _ *http.Request) *backend.Backend {
	if len(pool) == 0 {
		return nil
	}
	return pool[rand.IntN(len(pool))]
}

type weighted struct {
	mu      sync.Mutex
	current map[*backend.Backend]int
}

func (s *weighted) Pick(pool []*backend.Backend, _ *http.Request) *backend.Backend {
	s.mu.Lock()
	defer s.mu.Unlock()
	var best *backend.Backend
	total := 0
	for _, b := range pool {
		weight := b.Weight
		s.current[b] += weight
		total += weight
		if best == nil || s.current[b] > s.current[best] {
			best = b
		}
	}
	if best != nil {
		s.current[best] -= total
	}
	return best
}
