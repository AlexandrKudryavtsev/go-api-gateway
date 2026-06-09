package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/AlexandrKudryavtsev/go-api-gateway/pkg/logger"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig    `yaml:"server"`
	Logger   logger.Config   `yaml:"logger"`
	Backends []BackendConfig `yaml:"backends"`
	Routes   []RouteConfig   `yaml:"routes"`
	Auth     AuthConfig      `yaml:"auth"`
}

type ServerConfig struct {
	Port            int      `yaml:"port"`
	ReadTimeout     Duration `yaml:"read_timeout"`
	WriteTimeout    Duration `yaml:"write_timeout"`
	IdleTimeout     Duration `yaml:"idle_timeout"`
	ShutdownTimeout Duration `yaml:"shutdown_timeout"`
}

type BackendConfig struct {
	Name       string `yaml:"name"`
	URL        string `yaml:"url"`
	HealthPath string `yaml:"health_path"`
}

type RouteConfig struct {
	PathPrefix   string         `yaml:"path_prefix"`
	Backend      string         `yaml:"backend"`
	StripPrefix  string         `yaml:"strip_prefix"`
	AuthRequired bool           `yaml:"auth_required"`
	RateLimit    RouteRateLimit `yaml:"rate_limit"`
}

type RouteRateLimit struct {
	Enabled           bool `yaml:"enabled"`
	RequestsPerMinute int  `yaml:"requests_per_minute"`
}

type AuthType string

const (
	AuthAPIKey AuthType = "api_key"
)

type AuthConfig struct {
	Enabled bool     `yaml:"enabled"`
	Type    AuthType `yaml:"type"`
	Header  string   `yaml:"header"`
	Keys    []string `yaml:"keys"`
}

func LoadConfig(path string) (*Config, error) {
	byteData, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed read file: %w", err)
	}

	var cfg Config
	err = yaml.Unmarshal(byteData, &cfg)
	if err != nil {
		return nil, fmt.Errorf("failed unmarshal config: %w", err)
	}

	return &cfg, nil
}

func isValidURL(row string) bool {
	u, err := url.Parse(row)

	if err != nil {
		return false
	}

	return u.Scheme != "" && u.Host != "" && (u.Scheme == "http" || u.Scheme == "https")
}

func (c Config) Validate() error {
	// server
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port")
	}
	if c.Server.ReadTimeout.Duration <= 0 {
		return fmt.Errorf("invalid read timeout")
	}
	if c.Server.WriteTimeout.Duration <= 0 {
		return fmt.Errorf("invalid write timeout")
	}
	if c.Server.IdleTimeout.Duration <= 0 {
		return fmt.Errorf("invalid idle timeout")
	}
	if c.Server.ShutdownTimeout.Duration <= 0 {
		return fmt.Errorf("invalid shutdown timeout")
	}

	// logger
	format := strings.ToLower(strings.TrimSpace(string(c.Logger.Format)))
	if format != "json" && format != "text" {
		return fmt.Errorf("invalid logger format")
	}
	switch strings.ToLower(strings.TrimSpace(c.Logger.Level)) {
	case "debug", "info", "warn", "warning", "error":
	default:
		return fmt.Errorf("invalid logger level")
	}

	// backends
	if len(c.Backends) <= 0 {
		return fmt.Errorf("empty backends")
	}

	seen := make(map[string]struct{}, len(c.Backends))

	for i, backend := range c.Backends {
		name := strings.TrimSpace(backend.Name)
		backendURL := strings.TrimSpace(backend.URL)
		healthPath := strings.TrimSpace(backend.HealthPath)

		if !isValidURL(backendURL) {
			return fmt.Errorf("backend %d: invalid url", i)
		}
		if name == "" {
			return fmt.Errorf("backend %d: invalid name", i)
		}
		if healthPath == "" || !strings.HasPrefix(healthPath, "/") {
			return fmt.Errorf("backend %d: invalid health_path", i)
		}
		if _, ok := seen[name]; ok {
			return fmt.Errorf("backend %d: duplicate name", i)
		}
		seen[name] = struct{}{}
	}

	// routes
	if len(c.Routes) <= 0 {
		return fmt.Errorf("empty routes")
	}

	seenRoutes := make(map[string]struct{}, len(c.Routes))

	for i, route := range c.Routes {
		pathPrefix := strings.TrimSpace(route.PathPrefix)
		stripPrefix := strings.TrimSpace(route.StripPrefix)
		backend := strings.TrimSpace(route.Backend)

		if pathPrefix == "" || !strings.HasPrefix(pathPrefix, "/") {
			return fmt.Errorf("route %d: invalid path prefix", i)
		}
		if _, ok := seenRoutes[pathPrefix]; ok {
			return fmt.Errorf("route %d: duplicate path prefix %v", i, pathPrefix)
		}
		seenRoutes[pathPrefix] = struct{}{}

		if stripPrefix != "" && !strings.HasPrefix(stripPrefix, "/") {
			return fmt.Errorf("route %d: invalid strip prefix", i)
		}
		if backend == "" {
			return fmt.Errorf("route %d: invalid backend", i)
		}
		if _, ok := seen[backend]; !ok {
			return fmt.Errorf("route %d: backend not exist", i)
		}
		if route.RateLimit.Enabled && route.RateLimit.RequestsPerMinute <= 0 {
			return fmt.Errorf("route %d: invalid request per minute", i)
		}
	}

	// auth
	if c.Auth.Enabled {
		header := strings.TrimSpace(c.Auth.Header)

		if header == "" {
			return fmt.Errorf("invalid auth header")
		}

		switch c.Auth.Type {
		case AuthAPIKey:
		default:
			return fmt.Errorf("invalid auth type")
		}

		if len(c.Auth.Keys) <= 0 {
			return fmt.Errorf("empty auth keys")
		}

		seenKey := make(map[string]struct{}, len(c.Auth.Keys))
		for i, key := range c.Auth.Keys {
			key := strings.TrimSpace(key)

			if key == "" {
				return fmt.Errorf("key %d: invalid key", i)
			}
			if _, ok := seenKey[key]; ok {
				return fmt.Errorf("key %d: duplicate key", i)
			}

			seenKey[key] = struct{}{}
		}
	}
	return nil
}
