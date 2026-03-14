package metrics

import (
	"fmt"
	"github.com/dukeavi/hotpotato/internal/backend"
	"net/http"
	"strconv"
	"sync/atomic"
)

type Metrics struct{ Requests, Retries, Unavailable atomic.Uint64 }

func (m *Metrics) Write(w http.ResponseWriter, pool []*backend.Backend) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	fmt.Fprintf(w, "# TYPE hotpotato_requests_total counter\nhotpotato_requests_total %d\n# TYPE hotpotato_retries_total counter\nhotpotato_retries_total %d\n# TYPE hotpotato_unavailable_total counter\nhotpotato_unavailable_total %d\n", m.Requests.Load(), m.Retries.Load(), m.Unavailable.Load())
	for _, b := range pool {
		up := 1
		if b.Down.Load() {
			up = 0
		}
		label := strconv.Quote(b.URL.String())
		fmt.Fprintf(w, "hotpotato_backend_up{backend=%s} %d\nhotpotato_active_requests{backend=%s} %d\nhotpotato_backend_attempts_total{backend=%s} %d\n", label, up, label, b.Active.Load(), label, b.Attempts.Load())
	}
}
