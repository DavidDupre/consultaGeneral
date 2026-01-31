package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ms-consultaGeneral/internal/adapters/db/postgres"
	httpadapter "ms-consultaGeneral/internal/adapters/http"
	"ms-consultaGeneral/internal/application"
	"ms-consultaGeneral/internal/config"
	"ms-consultaGeneral/internal/infrastructure/database"
)

func main() {
	if err := run(); err != nil {
		_, _ = os.Stderr.WriteString("service stopped: " + err.Error() + "\n")
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Conectar a PostgreSQL
	dbConfig := database.Config{
		Host:            cfg.Database.Host,
		Port:            cfg.Database.Port,
		Database:        cfg.Database.Database,
		User:            cfg.Database.User,
		Password:        cfg.Database.Password,
		SSLMode:         cfg.Database.SSLMode,
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
	}

	db, err := database.NewDB(dbConfig)
	if err != nil {
		return err
	}
	logger.Info("Database connected", "database", cfg.Database.Database)

	// Crear repositorio y servicio
	repo := postgres.New(db)
	service := application.NewRadicadoService(repo)
	handler := httpadapter.NewHandler(service, cfg.HTTP)

	server := &http.Server{
		Addr:    cfg.HTTP.Addr,
		Handler: handler.Router(),
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("ms-consultaGeneral listening", "addr", cfg.HTTP.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutdown requested")
	case err := <-errCh:
		return err
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}
