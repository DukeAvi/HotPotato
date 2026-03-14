package scheduler

import (
	"github.com/dukeavi/hotpotato/internal/backend"
	"net/http"
	"sync/atomic"
)

type Scheduler interface {
	Pick([]*backend.Backend, *http.Request) *backend.Backend
}
type RoundRobin struct{ next atomic.Uint64 }

func (s *RoundRobin) Pick(pool []*backend.Backend, _ *http.Request) *backend.Backend {
	if len(pool) == 0 {
		return nil
	}
	return pool[(s.next.Add(1)-1)%uint64(len(pool))]
}
func New(name string) Scheduler {
	switch name {
	case "consistent_hash":
		return new(consistent)
	case "two_choices":
		return two{}
	case "least_active":
		return least{}
	case "random":
		return random{}
	case "weighted":
		return &weighted{current: make(map[*backend.Backend]int)}
	}
	return &RoundRobin{}
}
