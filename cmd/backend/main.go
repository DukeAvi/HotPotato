package main

import (
	"bytes"
	"flag"
	"log"
	"math"
	"math/rand/v2"
	"net/http"
	"os"
	"time"
)

func main() {
	addr := flag.String("listen", ":9000", "listen address")
	latency := flag.Duration("latency", 0, "base delay")
	jitter := flag.Duration("jitter", 0, "maximum extra delay")
	rate := flag.Float64("error-rate", 0, "fraction of 503 responses")
	size := flag.Int("size", 1024, "response bytes")
	gray := flag.Bool("gray", false, "keep health fast while delaying traffic")
	flag.Parse()
	if *latency < 0 || *jitter < 0 || *latency > time.Duration(math.MaxInt64)-*jitter || *size < 0 || *rate < 0 || *rate > 1 || math.IsNaN(*rate) {
		log.Fatal("invalid backend flags")
	}
	payload := bytes.Repeat([]byte("x"), *size)
	name, _ := os.Hostname()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Backend", name)
		health := r.URL.Path == "/health"
		if health && *gray {
			return
		}
		delay := *latency
		if *gray && !health && delay == 0 {
			delay = time.Second
		}
		if *jitter > 0 {
			delay += time.Duration(rand.Int64N(int64(*jitter)))
		}
		if !health {
			if extra, err := time.ParseDuration(r.URL.Query().Get("delay")); err == nil && extra > 0 {
				delay += min(extra, 5*time.Second, time.Duration(math.MaxInt64)-delay)
			}
		}
		if delay > 0 {
			timer := time.NewTimer(delay)
			defer timer.Stop()
			select {
			case <-timer.C:
			case <-r.Context().Done():
				return
			}
		}
		if !health && rand.Float64() < *rate {
			http.Error(w, "busy", 503)
			return
		}
		if !health {
			w.Write(payload)
		}
	})
	s := http.Server{Addr: *addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(s.ListenAndServe())
}
