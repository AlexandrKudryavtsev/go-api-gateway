package gateway

import (
	"net/http"
	"strings"

	"github.com/AlexandrKudryavtsev/go-api-gateway/internal/auth"
	"github.com/AlexandrKudryavtsev/go-api-gateway/internal/router"
)

type Gateway struct {
	router *router.Router
	auth   *auth.Auth
}

func New(router *router.Router, auth *auth.Auth) *Gateway {
	return &Gateway{
		router: router,
		auth:   auth,
	}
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
