package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"dataon-org-chart/internal/server"
	"dataon-org-chart/pkg/driver/database/postgre"

	"github.com/spf13/cobra"
)

const defaultPort = "3000"

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the org-chart HTTP server",
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := postgre.Init("")
		if err != nil {
			return err
		}
		sqlDB, err := db.DB()
		if err != nil {
			return err
		}
		defer func() {
			if closeErr := sqlDB.Close(); closeErr != nil {
				log.Printf("gagal menutup koneksi database: %v", closeErr)
			}
		}()

		app := server.New(db)
		port := getEnv("PORT", getEnv("APP_PORT", defaultPort))
		return listenWithGracefulShutdown(app, ":"+port)
	},
}

func listenWithGracefulShutdown(app interface {
	Listen(addr string) error
	ShutdownWithTimeout(timeout time.Duration) error
}, addr string) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Printf("Server Go Fiber berjalan di http://localhost%s", addr)
		if err := app.Listen(addr); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Println("Mematikan server secara graceful...")
		return app.ShutdownWithTimeout(5 * time.Second)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
