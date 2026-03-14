package failure

import (
	"context"
	"github.com/dukeavi/hotpotato/internal/config"
	"github.com/dukeavi/hotpotato/internal/health"
	"github.com/dukeavi/hotpotato/internal/proxy"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func proxyFor(t *testing.T, urls ...string) *proxy.Proxy {
	c := config.Config{Timeout: config.Duration(200 * time.Millisecond), DialTimeout: config.Duration(time.Second)}
	for _, u := range urls {
		c.Backends = append(c.Backends, config.Backend{URL: u, Weight: 1})
	}
	p := proxy.New(c)
	t.Cleanup(p.Close)
	return p
}
func request(p *proxy.Proxy, method string) int {
	w := httptest.NewRecorder()
	p.ServeHTTP(w, httptest.NewRequest(method, "/", nil))
	return w.Code
}
func TestFailover(t *testing.T) {
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(502) }))
	defer bad.Close()
	var hits atomic.Int64
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1) }))
	defer good.Close()
	for _, tc := range []struct {
		method string
		code   int
		hits   int64
	}{{"POST", 502, 0}, {"GET", 200, 1}} {
		p := proxyFor(t, bad.URL, good.URL)
		if got := request(p, tc.method); got != tc.code || hits.Load() != tc.hits || !p.Pool[0].Down.Load() {
			t.Fatal(tc.method, got, hits.Load())
		}
		p.Pool[1].Down.Store(true)
		if got := request(p, "GET"); got != 503 {
			t.Fatal(got)
		}
	}
}
func TestTimeout(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer up.Close()
	if got := request(proxyFor(t, up.URL), "GET"); got != 504 {
		t.Fatal(got)
	}
}

func TestConcurrentHealthChanges(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	first := httptest.NewServer(ok)
	defer first.Close()
	second := httptest.NewServer(ok)
	defer second.Close()
	p := proxyFor(t, first.URL, second.URL)

	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for down := true; ; down = !down {
			p.Pool[0].Down.Store(down)
			select {
			case <-stop:
				return
			default:
				runtime.Gosched()
			}
		}
	}()

	var workers sync.WaitGroup
	for range 8 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for range 20 {
				if got := request(p, http.MethodGet); got != http.StatusOK {
					t.Errorf("GET returned %d, want 200", got)
				}
			}
		}()
	}
	workers.Wait()
	close(stop)
	<-done
	for _, b := range p.Pool {
		if active := b.Active.Load(); active != 0 {
			t.Errorf("%s has %d active requests, want 0", b.URL, active)
		}
	}
}
func TestHealthRecovery(t *testing.T) {
	var sick atomic.Bool
	sick.Store(true)
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if sick.Load() {
			w.WriteHeader(503)
		}
	}))
	defer up.Close()
	p := proxyFor(t, up.URL)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); health.Run(ctx, p.Pool, 5*time.Millisecond, time.Second) }()
	defer func() { cancel(); <-done }()
	for _, down := range []bool{true, false} {
		sick.Store(down)
		deadline := time.Now().Add(3 * time.Second)
		for p.Pool[0].Down.Load() != down {
			if time.Now().After(deadline) {
				t.Fatal("health transition", down)
			}
			runtime.Gosched()
		}
	}
}
