package backends

import (
	"net/http/httputil"
	"net/url"
	"sync/atomic"
)

type Backend struct {
	Name       string
	URL        *url.URL
	HealthPath string
	Proxy      *httputil.ReverseProxy
	alive      atomic.Bool
}

func (b *Backend) IsHealthy() bool {
	return b.alive.Load()
}

func (b *Backend) SetHealthy(state bool) {
	b.alive.Store(state)
}
