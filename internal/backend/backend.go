package backend

import (
	"net/url"
	"sync/atomic"
)

type Backend struct {
	URL    *url.URL
	Weight int
	Active atomic.Int64
	Down   atomic.Bool
}
