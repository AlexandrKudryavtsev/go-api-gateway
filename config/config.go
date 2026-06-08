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

	// services
	if len(c.Backends) <= 0 {
		return fmt.Errorf("empty services")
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

	return nil
}
