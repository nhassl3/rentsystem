package app

import (
	"log/slog"
	"time"

	"github.com/nhassl3/rentsystem/internals/app/grpcapp"
	"github.com/nhassl3/rentsystem/internals/app/httpapp"
	"github.com/nhassl3/rentsystem/internals/domain/services/rentsystem"
	"github.com/nhassl3/rentsystem/internals/storage/sqlite"
)

type App struct {
	GRPCServer *grpcapp.App
	HTTPServer *httpapp.App
}

func MustLoadApp(
	log *slog.Logger,
	timeout time.Duration,
	gRPCHost string,
	gRPCPort int,
	HTTPHost string,
	HTTPPort int,
	storagePath string,
) *App {
	repository := sqlite.NewRepository(storagePath, timeout)

	rentSystemObj := rentsystem.NewDomainRentSystem(log, repository)

	return &App{
		GRPCServer: grpcapp.NewApp(log, gRPCHost, gRPCPort, rentSystemObj),
		HTTPServer: httpapp.NewApp(log, HTTPHost, HTTPPort, gRPCHost, gRPCPort, timeout),
	}
}
