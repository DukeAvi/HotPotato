package proxy

import (
	"github.com/dukeavi/hotpotato/internal/config"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func BenchmarkProxy(b *testing.B) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	defer up.Close()
	p := New(config.Config{Backends: []config.Backend{{URL: up.URL, Weight: 1}}, Timeout: config.Duration(time.Second), IdleTimeout: config.Duration(time.Minute)})
	defer p.Close()
	r := httptest.NewRequest("GET", "/payload", nil)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		p.ServeHTTP(w, r)
		if w.Code != 204 {
			b.Fatal(w.Code)
		}
	}
}
