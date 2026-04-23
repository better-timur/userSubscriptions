package app

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"

	"github.com/better-timur/userSubscriptions/internal/config"
	"github.com/better-timur/userSubscriptions/internal/db"
	"github.com/better-timur/userSubscriptions/internal/repository"
	"github.com/better-timur/userSubscriptions/internal/service"
	"github.com/better-timur/userSubscriptions/internal/transport/http/cors"
	"github.com/better-timur/userSubscriptions/internal/transport/http/report"
	"github.com/better-timur/userSubscriptions/internal/transport/http/subscription"
)

type App struct {
	server        *http.Server
	db            *sql.DB
	subsHandler   *subscription.Handler
	reportHandler *report.Handler
}

func New(cfg config.Config) (*App, error) {
	conn, err := db.NewPostgres(cfg.DB)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()

	sh := subscription.NewHandler(
		service.NewSubscriptionService(
			repository.NewPostgresRepository(conn),
		),
	)
	sh.Register(mux)

	rh := report.NewHandler(
		service.NewReportService(conn),
	)
	rh.Register(mux)

	slog.Info("http handlers registered")

	return &App{
		server: &http.Server{
			Addr:    cfg.App.Port,
			Handler: cors.Middleware(mux),
		},
		db:            conn,
		subsHandler:   sh,
		reportHandler: rh,
	}, nil
}

func (app *App) Run() error {
	slog.Info("http server listening", "addr", app.server.Addr)
	if err := app.server.ListenAndServe(); err != nil {
		return err
	}
	if app.db != nil {
		_ = app.db.Close()
	}
	return nil
}

func (app *App) Shutdown(ctx context.Context) error {
	slog.Info("shutting down http server")
	var shutdownErr error
	if err := app.server.Shutdown(ctx); err != nil {
		shutdownErr = err
	}
	if app.db != nil {
		_ = app.db.Close()
		slog.Info("database connection closed")
	}
	return shutdownErr
}
