package httpapp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/nhassl3/rentsystem/internals/http/handlers"
	"github.com/nhassl3/rentsystem/internals/http/handlers/view"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const opStart = "httpapp.MustStart"

type App struct {
	log        *slog.Logger
	httpServer *http.Server
	host       string
	port       int
}

func NewApp(
	log *slog.Logger,
	httpHost string,
	httpPort int,
	grpcHost string,
	grpcPort int,
	timeout time.Duration,
) *App {
	grpcAddr := fmt.Sprintf("%s:%d", grpcHost, grpcPort)
	conn, err := grpc.NewClient(grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(fmt.Errorf("failed to create gRPC client: %w", err))
	}

	h := handlers.NewHandler(log, conn, timeout)

	viewHandler := view.NewGetHandler(h)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/cars", viewHandler.ListCars)
	mux.HandleFunc("GET /api/car/{id}", viewHandler.GetCar)

	handler := corsMiddleware(mux)

	httpServer := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", httpHost, httpPort),
		Handler:      handler,
		ReadTimeout:  timeout,
		WriteTimeout: timeout,
	}

	return &App{
		log:        log,
		httpServer: httpServer,
		host:       httpHost,
		port:       httpPort,
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		next.ServeHTTP(w, r)
	})
}

func (app *App) MustStart(sig chan os.Signal) {
	log := app.log.With(slog.String("op", opStart), slog.Int("port", app.port))

	log.Info("HTTP server started", slog.String("address", app.httpServer.Addr))

	if err := app.httpServer.ListenAndServe(); err != nil && errors.Is(err, http.ErrServerClosed) && (<-sig).String() != os.Interrupt.String() {
		panic(fmt.Errorf("%s: %w", opStart, err))
	}
}

func (app *App) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), app.httpServer.ReadTimeout)
	defer cancel()
	if err := app.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("%s: %w", opStart, err)
	}
	return nil
}
