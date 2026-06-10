package gateway

import (
	"log/slog"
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
	log     *slog.Logger
}

func New(router *router.Router, auth *auth.Auth, limiter *ratelimiter.Limiter, log *slog.Logger) *Gateway {
	return &Gateway{
		router:  router,
		auth:    auth,
		limiter: limiter,
		log:     log,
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
		g.log.Info("request unauthorized", "path", r.URL.Path, "route", route.PathPrefix)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if route.RateLimit.Enabled {
		key := g.clientID(r)

		allow := g.limiter.Allow(route.PathPrefix, key, route.RateLimit.RequestsPerMinute)

		if !allow {
			g.log.Info("rate limit exceeded", "path", r.URL.Path, "route", route.PathPrefix)
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}
	}

	if !route.Backend.IsHealthy() {
		g.log.Info("backend unavailable", "path", r.URL.Path, "route", route.PathPrefix, "backend", route.Backend.Name)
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
