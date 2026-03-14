package scheduler

import (
	"github.com/dukeavi/hotpotato/internal/backend"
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
func TestWeighted(t *testing.T) {
	pool := []*backend.Backend{{Weight: 3}, {Weight: 1}}
	s := New("weighted")
	count := 0
	for i := 0; i < 40; i++ {
		if s.Pick(pool, nil) == pool[0] {
			count++
		}
	}
	if count != 30 {
		t.Fatal(count)
	}
}
func TestLoadAware(t *testing.T) {
	pool := []*backend.Backend{{}, {}}
	pool[0].Active.Store(3)
	for _, name := range []string{"least_active", "two_choices"} {
		s := New(name)
		for i := 0; i < 20; i++ {
			if s.Pick(pool, nil) != pool[1] {
				t.Fatal(name)
			}
		}
	}
}
func TestRandom(t *testing.T) {
	pool := []*backend.Backend{{}, {}}
	s := New("random")
	if s.Pick(nil, nil) != nil {
		t.Fatal("empty pool")
	}
	for i := 0; i < 50; i++ {
		b := s.Pick(pool, nil)
		if b != pool[0] && b != pool[1] {
			t.Fatal("unknown backend")
		}
	}
}
