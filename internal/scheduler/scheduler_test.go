package scheduler

import (
	"hotpotato/internal/backend"
	"testing"
)

func TestRoundRobin(t *testing.T) {
	s := New("round_robin")
	pool := []*backend.Backend{{}, {}, {}}
	if s.Pick(nil, nil) != nil {
		t.Fatal("empty pool")
	}
	for i := 0; i < 9; i++ {
		if s.Pick(pool, nil) != pool[i%3] {
			t.Fatal(i)
		}
	}
}
