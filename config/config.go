package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/AlexandrKudryavtsev/go-api-gateway/pkg/logger"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Server ServerConfig  `yaml:"server"`
	Logger logger.Config `yaml:"logger"`
}

type ServerConfig struct {
	Port            int      `yaml:"port"`
	ReadTimeout     Duration `yaml:"read_timeout"`
	WriteTimeout    Duration `yaml:"write_timeout"`
	IdleTimeout     Duration `yaml:"idle_timeout"`
	ShutdownTimeout Duration `yaml:"shutdown_timeout"`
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

func (c Config) Validate() error {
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

	if c.Logger.Format != "json" && c.Logger.Format != "text" {
		return fmt.Errorf("invalid logger format")
	}

	switch strings.ToLower(strings.TrimSpace(c.Logger.Level)) {
	case "debug", "info", "warn", "warning", "error":
	default:
		return fmt.Errorf("invalid logger level")
	}

	return nil
}
