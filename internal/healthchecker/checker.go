package healthchecker

import (
	"context"
	"net/http"
	"time"

	"github.com/AlexandrKudryavtsev/go-api-gateway/internal/backends"
)

type Checker struct {
	client   *http.Client
	interval time.Duration
	backends []*backends.Backend
}

func New(registry *backends.Registry) *Checker {
	return &Checker{
		client:   &http.Client{Timeout: 5 * time.Second},
		interval: 1 * time.Minute,
		backends: registry.All(),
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
		alive := c.checkBackend(backend)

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
