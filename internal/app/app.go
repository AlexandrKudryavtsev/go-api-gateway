package app

import (
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/AlexandrKudryavtsev/go-api-gateway/config"
	"github.com/AlexandrKudryavtsev/go-api-gateway/pkg/httpserver"
	"github.com/AlexandrKudryavtsev/go-api-gateway/pkg/logger"
)

func Run(cfg *config.Config) error {
	log := logger.New(cfg.Logger)

	mux := http.NewServeMux()
	httpServer := httpserver.New(
		mux,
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
	}

	return nil
}
