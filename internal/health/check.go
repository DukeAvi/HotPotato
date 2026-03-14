package health

import (
	"context"
	"github.com/dukeavi/hotpotato/internal/backend"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

func Run(ctx context.Context, pool []*backend.Backend, interval, timeout time.Duration) {
	tr := &http.Transport{IdleConnTimeout: interval * 2}
	defer tr.CloseIdleConnections()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }, Timeout: timeout, Transport: tr}
	var wg sync.WaitGroup
	for _, b := range pool {
		wg.Add(1)
		go func() {
			defer wg.Done()
			u := b.URL.ResolveReference(&url.URL{Path: "/health"})
			ticker := time.NewTicker(interval)
			defer ticker.Stop()
			for {
				r, _ := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
				res, err := client.Do(r)
				ok := err == nil && res.StatusCode/100 == 2
				if res != nil {
					io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
					res.Body.Close()
				}
				if ctx.Err() != nil {
					return
				}
				b.Health(ok)
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
				}
			}
		}()
	}
	wg.Wait()
}
