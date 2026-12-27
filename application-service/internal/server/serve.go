package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/regiewby/digibank/application-service/internal/server/config"
	"github.com/regiewby/digibank/common/slog"
)

const (
	serverLogTag           = "server"
	defaultPort            = 8081
	defaultReadTimeout     = 15 * time.Second
	defaultWriteTimeout    = 15 * time.Second
	defaultIdleTimeout     = 60 * time.Second
	defaultShutdownTimeout = 10 * time.Second
)

// Serve starts the HTTP server with graceful shutdown on SIGINT/SIGTERM.
func Serve(handler http.Handler, appConfig *config.AppConfig, cleanups ...func(context.Context) error) error {
	addr := getAddr(appConfig)

	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       defaultReadTimeout,
		WriteTimeout:      defaultWriteTimeout,
		IdleTimeout:       defaultIdleTimeout,
	}

	signalCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		slog.Default().Info(serverLogTag, "starting HTTP server", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err, ok := <-errCh:
		if !ok || err == nil {
			return nil
		}
		return fmt.Errorf("http server error: %w", err)
	case <-signalCtx.Done():
		slog.Default().Info(serverLogTag, "shutdown signal received, draining in-flight requests...")
		stop()
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), defaultShutdownTimeout)
	defer cancel()

	var shutdownErrs []error
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.FromContext(shutdownCtx).Error(serverLogTag, "forced server shutdown", slog.Err(err))
		shutdownErrs = append(shutdownErrs, fmt.Errorf("server shutdown: %w", err))
	}

	for _, cleanup := range cleanups {
		if cleanup == nil {
			continue
		}
		if err := cleanup(shutdownCtx); err != nil {
			slog.FromContext(shutdownCtx).Error(serverLogTag, "cleanup failed", slog.Err(err))
			shutdownErrs = append(shutdownErrs, err)
		}
	}

	if err := errors.Join(shutdownErrs...); err != nil {
		return err
	}

	slog.Default().Info(serverLogTag, "server exited gracefully")
	return nil
}

func getAddr(cfg *config.AppConfig) string {
	host := ""
	port := defaultPort
	if cfg != nil {
		host = cfg.Host
		if cfg.Port > 0 {
			port = cfg.Port
		}
	}
	return fmt.Sprintf("%s:%d", host, port)
}
