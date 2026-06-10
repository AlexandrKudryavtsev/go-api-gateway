package backends

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/AlexandrKudryavtsev/go-api-gateway/config"
)

type Registry struct {
	backends map[string]*Backend
}

func NewRegistry(cfg []config.BackendConfig, log *slog.Logger) (*Registry, error) {
	backends := make(map[string]*Backend, len(cfg))

	for i, backend := range cfg {
		name := strings.TrimSpace(backend.Name)
		healthPath := strings.TrimSpace(backend.HealthPath)

		if name == "" {
			return nil, fmt.Errorf("backend %d: invalid name", i)
		}
		if _, ok := backends[name]; ok {
			return nil, fmt.Errorf("backend %d: duplicate name %v", i, name)
		}

		if healthPath == "" || !strings.HasPrefix(healthPath, "/") {
			return nil, fmt.Errorf("backend %v: invalid health path", name)
		}

		u, err := url.Parse(strings.TrimSpace(backend.URL))
		if err != nil || u.Scheme == "" || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return nil, fmt.Errorf("backend %v: invalid url", name)
		}

		b := &Backend{
			Name:       name,
			HealthPath: healthPath,
			URL:        u,
			Proxy:      httputil.NewSingleHostReverseProxy(u),
		}

		b.Proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
			b.SetHealthy(false)

			log.Error("bad gateway", "error", err)
			http.Error(w, http.StatusText(http.StatusBadGateway), http.StatusBadGateway)
		}

		backends[name] = b
	}

	return &Registry{
		backends: backends,
	}, nil
}

func (r *Registry) Get(name string) (*Backend, bool) {
	backend, ok := r.backends[strings.TrimSpace(name)]

	return backend, ok
}

func (r *Registry) All() []*Backend {
	all := make([]*Backend, 0, len(r.backends))

	for _, backend := range r.backends {
		all = append(all, backend)
	}

	return all
}
