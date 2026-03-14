package proxy

import (
	"context"
	"errors"
	"github.com/dukeavi/hotpotato/internal/backend"
	"github.com/dukeavi/hotpotato/internal/config"
	"github.com/dukeavi/hotpotato/internal/metrics"
	"github.com/dukeavi/hotpotato/internal/scheduler"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"slices"
	"time"
)

type trip func(*http.Request) (*http.Response, error)

func (f trip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type Proxy struct {
	Metrics   metrics.Metrics
	Pool      []*backend.Backend
	s         scheduler.Scheduler
	transport *http.Transport
	timeout   time.Duration
	slowStart time.Duration
}

func New(c config.Config) *Proxy {
	tr := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: time.Duration(c.DialTimeout), KeepAlive: 30 * time.Second}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          512,
		MaxIdleConnsPerHost:   128,
		IdleConnTimeout:       time.Duration(c.IdleTimeout),
		ResponseHeaderTimeout: time.Duration(c.Timeout),
		TLSHandshakeTimeout:   time.Duration(c.DialTimeout),
		ExpectContinueTimeout: time.Second,
	}
	p := &Proxy{slowStart: time.Duration(c.SlowStart), s: scheduler.New(c.Algorithm), transport: tr, timeout: time.Duration(c.Timeout)}
	for _, spec := range c.Backends {
		u, _ := url.Parse(spec.URL)
		p.Pool = append(p.Pool, &backend.Backend{URL: u, Weight: spec.Weight})
	}
	return p
}
func (p *Proxy) Close() { p.transport.CloseIdleConnections() }
func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.Metrics.Requests.Add(1)
	pool := make([]*backend.Backend, 0, len(p.Pool))
	var fallback *backend.Backend
	for _, b := range p.Pool {
		if !b.Down.Load() {
			fallback = b
			if !b.Ready(p.slowStart) {
				continue
			}
			pool = append(pool, b)
		}
	}
	// Slow start should not reject traffic when only recovering peers are up.
	if len(pool) == 0 && fallback != nil {
		pool = append(pool, fallback)
	}
	b := p.s.Pick(pool, r)
	if b == nil {
		p.Metrics.Unavailable.Add(1)
		http.Error(w, "no backend", 503)
		return
	}
	b.Active.Add(1)
	b.Attempts.Add(1)
	defer func() { b.Active.Add(-1) }()
	ctx, cancel := context.WithTimeout(r.Context(), p.timeout)
	defer cancel()
	send := func(out *http.Request) (*http.Response, error) {
		res, err := p.transport.RoundTrip(out)
		if !failed(res, err) || r.Context().Err() != nil {
			return res, err
		}
		b.Down.Store(true)
		// Retry only when the request can be replayed safely within its original deadline.
		if !idempotent(out.Method) || ctx.Err() != nil || (out.Body != nil && out.Body != http.NoBody && r.GetBody == nil) {
			return res, err
		}
		pool = slices.DeleteFunc(pool, func(other *backend.Backend) bool { return other == b || other.Down.Load() })
		next := p.s.Pick(pool, r)
		if next == nil {
			return res, err
		}
		retry := out.Clone(ctx)
		if r.GetBody != nil {
			body, e := r.GetBody()
			if e != nil {
				return res, err
			}
			retry.Body = body
		}
		if res != nil {
			res.Body.Close()
		}
		b.Active.Add(-1)
		b = next
		p.Metrics.Retries.Add(1)
		b.Active.Add(1)
		b.Attempts.Add(1)
		retry.URL.Scheme = b.URL.Scheme
		retry.URL.Host = b.URL.Host
		retry.Host = ""
		res, err = p.transport.RoundTrip(retry)
		if failed(res, err) && r.Context().Err() == nil {
			b.Down.Store(true)
		}
		return res, err
	}
	rp := httputil.ReverseProxy{
		Transport: trip(send),
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(b.URL)
			pr.SetXForwarded()
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			var ne net.Error
			if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()) {
				http.Error(w, "gateway timeout", 504)
				return
			}
			http.Error(w, "bad gateway", 502)
		},
	}
	rp.ServeHTTP(w, r.WithContext(ctx))
}
func failed(res *http.Response, err error) bool {
	return err != nil || res.StatusCode == 502 || res.StatusCode == 503 || res.StatusCode == 504
}
func idempotent(method string) bool {
	switch method {
	case "GET", "HEAD", "PUT", "DELETE", "OPTIONS", "TRACE":
		return true
	}
	return false
}
