package scheduler

import (
	"github.com/dukeavi/hotpotato/internal/backend"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
)

func TestHashRemap(t *testing.T) {
	pool := make([]*backend.Backend, 4)
	for i := range pool {
		pool[i] = &backend.Backend{URL: &url.URL{Host: "node" + strconv.Itoa(i)}}
	}
	a, b := new(consistent), new(consistent)
	r := httptest.NewRequest("GET", "/", nil)
	moved := 0
	for i := 0; i < 10000; i++ {
		r.Header.Set("X-Hash-Key", strconv.Itoa(i))
		before, after := a.Pick(pool[:3], r), b.Pick(pool, r)
		if before != after {
			if after != pool[3] {
				t.Fatal("moved between old nodes")
			}
			moved++
		}
	}
	if moved < 1700 || moved > 3300 {
		t.Fatalf("remapped %.1f%%", float64(moved)/100)
	}
}
