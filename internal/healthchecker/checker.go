package healthchecker

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/AlexandrKudryavtsev/go-api-gateway/internal/backends"
)

type Checker struct {
	client   *http.Client
	interval time.Duration
	backends []*backends.Backend
	log      *slog.Logger
}

func New(registry *backends.Registry, log *slog.Logger) *Checker {
	return &Checker{
		client:   &http.Client{Timeout: 5 * time.Second},
		interval: 1 * time.Minute,
		backends: registry.All(),
		log:      log,
	}
}

func (c *Checker) checkBackend(backend *backends.Backend) bool {
	path := backend.URL.String() + backend.HealthPath
	resp, err := c.client.Get(path)
	if err != nil {
		return false
	}

	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}

func (c *Checker) CheckOnce() {
	for _, backend := range c.backends {
		wasAlive := backend.IsHealthy()

		alive := c.checkBackend(backend)

		if wasAlive != alive {
			c.log.Info("health state changed", "backend", backend.Name, "alive", alive)
		}
		backend.SetHealthy(alive)
	}
}

func (c *Checker) Start(ctx context.Context) {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	c.CheckOnce()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.CheckOnce()
		}
	}
}
