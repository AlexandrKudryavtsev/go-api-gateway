package router

import (
	"fmt"
	"sort"
	"strings"

	"github.com/AlexandrKudryavtsev/go-api-gateway/config"
	"github.com/AlexandrKudryavtsev/go-api-gateway/internal/backends"
)

type Route struct {
	PathPrefix   string
	StripPrefix  string
	AuthRequired bool
	RateLimit    config.RouteRateLimit
	Backend      *backends.Backend
}

type Router struct {
	routes []*Route
}

func New(cfg []config.RouteConfig, registry *backends.Registry) (*Router, error) {
	routes := make([]*Route, 0, len(cfg))

	for i, route := range cfg {
		pathPrefix := strings.TrimSpace(route.PathPrefix)
		stripPrefix := strings.TrimSpace(route.StripPrefix)
		backendName := strings.TrimSpace(route.Backend)
		backend, ok := registry.Get(backendName)
		if !ok {
			return nil, fmt.Errorf("route %d: backend not exist", i)
		}

		routes = append(routes, &Route{
			PathPrefix:   pathPrefix,
			StripPrefix:  stripPrefix,
			Backend:      backend,
			AuthRequired: route.AuthRequired,
			RateLimit:    route.RateLimit,
		})
	}

	sort.Slice(routes, func(i, j int) bool {
		return len(routes[i].PathPrefix) > len(routes[j].PathPrefix)
	})

	return &Router{
		routes: routes,
	}, nil
}

func (r *Router) Match(path string) (*Route, bool) {
	for _, route := range r.routes {
		if path == route.PathPrefix || strings.HasPrefix(path, route.PathPrefix+"/") {
			return route, true
		}
	}

	return nil, false
}
