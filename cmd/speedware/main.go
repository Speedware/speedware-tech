package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/speedware/speedware-tech/internal/auth"
	"github.com/speedware/speedware-tech/internal/config"
	"github.com/speedware/speedware-tech/internal/files"
	"github.com/speedware/speedware-tech/internal/store"
	"github.com/speedware/speedware-tech/internal/translate"
	"github.com/speedware/speedware-tech/internal/web"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()
	st, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer st.Pool.Close()
	if err := st.Migrate(ctx); err != nil {
		return err
	}

	authService := auth.New(st.Pool)
	hasAdmin, err := authService.EnsureAdmin(ctx, cfg.AdminLogin, cfg.AdminPassword)
	if err != nil {
		return err
	}
	if !hasAdmin {
		slog.Warn("admin is not created: set ADMIN_LOGIN and ADMIN_PASSWORD")
	}

	storage, err := files.New(cfg.DataDir)
	if err != nil {
		return err
	}
	translator := translate.New(st, cfg.TranslateURL)
	go translator.Run(ctx)
	handler, err := web.New(cfg, st, authService, storage, translator)
	if err != nil {
		return err
	}

	server := &http.Server{
		Addr:              net.JoinHostPort(cfg.Host, cfg.Port),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	slog.Info("listening", "host", cfg.Host, "port", cfg.Port)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdown); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return nil
}
