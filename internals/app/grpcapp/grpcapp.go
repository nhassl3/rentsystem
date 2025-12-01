package grpcapp

import (
	"fmt"
	"log/slog"
	"net"

	rentsystemDomain "github.com/nhassl3/rentsystem/internals/domain/services/rentsystem"
	"github.com/nhassl3/rentsystem/internals/grpc/rentsystem"
	"google.golang.org/grpc"
)

const opStart = "grpcapp.Start"

type App struct {
	log        *slog.Logger
	gRPCServer *grpc.Server
	host       string
	port       int
}

func NewApp(log *slog.Logger, host string, port int, rentSystemObj *rentsystemDomain.DomainRentSystem) *App {
	gRPCServer := grpc.NewServer()

	rentsystem.Register(gRPCServer, rentSystemObj)

	return &App{
		log:        log,
		gRPCServer: gRPCServer,
		host:       host,
		port:       port,
	}
}

func (app *App) MustStart() {
	log := app.log.With(slog.String("op", opStart), slog.Int("port", app.port))

	l, err := net.Listen("tcp", fmt.Sprintf("%s:%d", app.host, app.port))
	if err != nil {
		panic(err)
	}

	log.Info("Server started")

	if err := app.gRPCServer.Serve(l); err != nil {
		panic(err)
	}
}

func (app *App) Stop() {
	app.gRPCServer.GracefulStop()
}
