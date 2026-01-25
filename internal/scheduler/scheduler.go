package scheduler

import (
	"hotpotato/internal/backend"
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
func New(name string) Scheduler { return &RoundRobin{} }
