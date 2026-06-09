package gateway

import (
	"net/http"
	"strings"

	"github.com/AlexandrKudryavtsev/go-api-gateway/internal/router"
)

type Gateway struct {
	router *router.Router
}

func New(router *router.Router) *Gateway {
	return &Gateway{
		router: router,
	}
}

func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	route, ok := g.router.Match(r.URL.Path)
	if !ok {
		http.NotFound(w, r)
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
