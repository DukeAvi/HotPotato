package proxy

import (
	"context"
	"hotpotato/internal/backend"
	"hotpotato/internal/config"
	"hotpotato/internal/scheduler"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"
)

type Proxy struct {
	Pool      []*backend.Backend
	s         scheduler.Scheduler
	transport *http.Transport
	timeout   time.Duration
}

func New(c config.Config) *Proxy {
	tr := &http.Transport{DialContext: (&net.Dialer{Timeout: time.Duration(c.DialTimeout), KeepAlive: 30 * time.Second}).DialContext, ForceAttemptHTTP2: true, MaxIdleConns: 512, MaxIdleConnsPerHost: 128, IdleConnTimeout: time.Duration(c.IdleTimeout), ResponseHeaderTimeout: time.Duration(c.Timeout), TLSHandshakeTimeout: time.Duration(c.DialTimeout), ExpectContinueTimeout: time.Second}
	p := &Proxy{s: scheduler.New(c.Algorithm), transport: tr, timeout: time.Duration(c.Timeout)}
	for _, spec := range c.Backends {
		u, _ := url.Parse(spec.URL)
		p.Pool = append(p.Pool, &backend.Backend{URL: u, Weight: spec.Weight})
	}
	return p
}
func (p *Proxy) Close() { p.transport.CloseIdleConnections() }
func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	pool := make([]*backend.Backend, 0, len(p.Pool))
	for _, b := range p.Pool {
		if !b.Down.Load() {
			pool = append(pool, b)
		}
	}
	b := p.s.Pick(pool, r)
	if b == nil {
		http.Error(w, "no backend", 503)
		return
	}
	b.Active.Add(1)
	defer b.Active.Add(-1)
	ctx, cancel := context.WithTimeout(r.Context(), p.timeout)
	defer cancel()
	rp := httputil.ReverseProxy{Transport: p.transport, Rewrite: func(pr *httputil.ProxyRequest) { pr.SetURL(b.URL); pr.SetXForwarded() }, ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) { http.Error(w, "bad gateway", 502) }}
	rp.ServeHTTP(w, r.WithContext(ctx))
}
