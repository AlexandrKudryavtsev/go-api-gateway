package gateway

import (
	"net"
	"net/http"
	"strings"

	"github.com/AlexandrKudryavtsev/go-api-gateway/internal/auth"
	"github.com/AlexandrKudryavtsev/go-api-gateway/internal/ratelimiter"
	"github.com/AlexandrKudryavtsev/go-api-gateway/internal/router"
)

type Gateway struct {
	router  *router.Router
	auth    *auth.Auth
	limiter *ratelimiter.Limiter
}

func New(router *router.Router, auth *auth.Auth, limiter *ratelimiter.Limiter) *Gateway {
	return &Gateway{
		router:  router,
		auth:    auth,
		limiter: limiter,
	}
}

func (g *Gateway) clientID(r *http.Request) string {
	key := g.auth.APIKey(r)

	if key == "" {
		addr := r.RemoteAddr
		host, _, err := net.SplitHostPort(addr)
		if err == nil {
			key = host
		} else {
			key = addr
		}
	}

	return key
}

func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	route, ok := g.router.Match(r.URL.Path)
	if !ok {
		http.NotFound(w, r)
		return
	}

	if route.AuthRequired && !g.auth.Authorize(r) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if route.RateLimit.Enabled {
		key := g.clientID(r)

		allow := g.limiter.Allow(route.PathPrefix, key, route.RateLimit.RequestsPerMinute)

		if !allow {
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}
	}

	if !route.Backend.IsHealthy() {
		http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
		return
	}

	proxyReq := r.Clone(r.Context())

	if route.StripPrefix != "" {
		withoutPrefix := strings.TrimPrefix(r.URL.Path, route.StripPrefix)

		if withoutPrefix == "" {
			proxyReq.URL.Path = "/"
		} else {
			proxyReq.URL.Path = withoutPrefix
		}
	}

	route.Backend.Proxy.ServeHTTP(w, proxyReq)
}
