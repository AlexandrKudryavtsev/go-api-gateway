package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/AlexandrKudryavtsev/go-api-gateway/config"
	"github.com/AlexandrKudryavtsev/go-api-gateway/internal/auth"
	"github.com/AlexandrKudryavtsev/go-api-gateway/internal/backends"
	"github.com/AlexandrKudryavtsev/go-api-gateway/internal/gateway"
	"github.com/AlexandrKudryavtsev/go-api-gateway/internal/healthchecker"
	"github.com/AlexandrKudryavtsev/go-api-gateway/internal/ratelimiter"
	"github.com/AlexandrKudryavtsev/go-api-gateway/internal/router"
	"github.com/AlexandrKudryavtsev/go-api-gateway/pkg/httpserver"
	"github.com/AlexandrKudryavtsev/go-api-gateway/pkg/logger"
)

func Run(cfg *config.Config) error {
	log := logger.New(cfg.Logger)

	registry, err := backends.NewRegistry(cfg.Backends, log)
	if err != nil {
		log.Error("failed create backend registry", "error", err)
		return fmt.Errorf("failed create backend registry: %w", err)
	}

	log.Info("create backend registry")
	for _, backend := range registry.All() {
		log.Info("backend registered",
			"name", backend.Name,
			"url", backend.URL.String(),
			"health_path", backend.HealthPath,
		)
	}

	router, err := router.New(cfg.Routes, registry)
	if err != nil {
		log.Error("failed create router", "error", err)
		return fmt.Errorf("failed create router: %w", err)
	}
	log.Info("create router")

	auth := auth.New(cfg.Auth)
	log.Info("create auth")

	limiter := ratelimiter.New()
	log.Info("create limiter")

	gate := gateway.New(router, auth, limiter, log)
	log.Info("create gateway")

	checker := healthchecker.New(registry, log)

	checkerContext, cancelCheckContext := context.WithCancel(context.Background())
	defer cancelCheckContext()

	go checker.Start(checkerContext)

	httpServer := httpserver.New(
		gate,
		httpserver.Port(cfg.Server.Port),
		httpserver.ReadTimeout(cfg.Server.ReadTimeout.Duration),
		httpserver.WriteTimeout(cfg.Server.WriteTimeout.Duration),
		httpserver.IdleTimeout(cfg.Server.IdleTimeout.Duration),
		httpserver.ShutdownTimeout(cfg.Server.ShutdownTimeout.Duration),
	)
	httpServer.Start()

	log.Info("server started", "port", cfg.Server.Port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(quit)

	select {
	case err, ok := <-httpServer.Notify():
		cancelCheckContext()

		if ok && err != nil {
			log.Error("http server", "error", err)
			return err
		}

	case sig := <-quit:
		log.Info("received signal", "signal", sig)

		if err := httpServer.Shutdown(); err != nil {
			log.Error("http server shutdown", "error", err)
			return err
		}
		log.Info("http server stopped")

		cancelCheckContext()
	}

	return nil
}
