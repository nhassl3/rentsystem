//go:generate go build -o ./buld/rentsystem ./cmd/rentsystem
package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/nhassl3/rentsystem/internals/app"
	"github.com/nhassl3/rentsystem/internals/config"
	"github.com/nhassl3/rentsystem/internals/lib/logger"
)

var (
	cfg *config.Config
	log *slog.Logger
)

func init() {
	cfg = config.MustLoad()

	log = logger.MustLoad(cfg.EnvLevel)
	slog.SetDefault(log)
}

func main() {
	log.Info("Starting RentSystem service",
		slog.Int("GRPC Port", cfg.GRPC.Port),
		slog.Int("HTTP Port", cfg.HTTP.Port),
	)

	application := app.MustLoadApp(
		log,
		cfg.Timeout,
		cfg.GRPC.Host,
		cfg.GRPC.Port,
		cfg.HTTP.Host,
		cfg.HTTP.Port,
		cfg.StoragePath,
	)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGKILL)

	go application.GRPCServer.MustStart()

	go application.HTTPServer.MustStart(sig)

	sign := <-sig

	// Graceful shutdown
	application.GRPCServer.Stop()
	if err := application.HTTPServer.Stop(); err != nil {
		log.Error("Failed to stop http server")
	}

	log.Info("Application stopped", slog.String("sign", sign.String()))
}
