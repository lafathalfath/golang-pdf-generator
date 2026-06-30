package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog/log"
	"golangpdf/config"
)

func NewServer(cfg *config.Config, handler http.Handler) *http.Server {
	readHeaderTimeout := time.Duration(cfg.HTTP.ReadHeaderTimeoutSecs) * time.Second
	if readHeaderTimeout == 0 {
		readHeaderTimeout = 5 * time.Second // safe default against Slowloris attacks
	}
	return &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.HTTP.Port),
		Handler:           handler,
		ReadTimeout:       time.Duration(cfg.HTTP.ReadTimeoutSecs) * time.Second,
		WriteTimeout:      time.Duration(cfg.HTTP.WriteTimeoutSecs) * time.Second,
		ReadHeaderTimeout: readHeaderTimeout,
	}
}

func Run(ctx context.Context, srv *http.Server) error {
	errChan := make(chan error, 1)

	go func() {
		log.Info().Str("addr", srv.Addr).Msg("server starting")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	select {
	case err := <-errChan:
		return err
	case <-quit:
		log.Info().Msg("shutting down server")
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}

	log.Info().Msg("server stopped")
	return nil
}
