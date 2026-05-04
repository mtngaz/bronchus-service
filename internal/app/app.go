package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	_ "github.com/lib/pq"

	"bronchus-service/internal/config"
	"bronchus-service/internal/httpapi"
	"bronchus-service/internal/storage"
)

type App struct {
	db   *sql.DB
	http *http.Server
}

func New(port int) (*App, error) {
	db, err := sql.Open("postgres", config.DatabaseDSN())
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	repo := storage.NewBookingRepository(db)
	handler := httpapi.NewHandler(repo)

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: handler.Routes(),
	}

	return &App{
		db:   db,
		http: server,
	}, nil
}

func (a *App) Run() error {
	err := a.http.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (a *App) Shutdown(ctx context.Context) error {
	if a.http == nil {
		return nil
	}
	return a.http.Shutdown(ctx)
}

func (a *App) Close() error {
	if a.db == nil {
		return nil
	}
	return a.db.Close()
}
