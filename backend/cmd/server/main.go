// Command server runs the Cinémathèque REST API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"cinematheque/internal/config"
	"cinematheque/internal/handler"
	"cinematheque/internal/opensubtitles"
	"cinematheque/internal/repository/file"
	"cinematheque/internal/repository/mock"
	"cinematheque/internal/repository/postgres"
	"cinematheque/internal/router"
	"cinematheque/internal/service"
	"cinematheque/internal/storage"
	"cinematheque/internal/transcode"
	"cinematheque/internal/wikipedia"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	deps, closeStore, err := open(ctx, cfg, log)
	if err != nil {
		return err
	}
	defer closeStore()
	services := service.New(deps)

	if len(os.Args) == 3 && os.Args[1] == "reset-password" {
		password, err := services.ResetPasswordByUsername(ctx, os.Args[2])
		if err != nil {
			return fmt.Errorf("reset password for %q: %w", os.Args[2], err)
		}
		fmt.Printf("New password for %s: %s\n", os.Args[2], password)
		return nil
	}

	generated, err := services.CreateFirstAdmin(ctx, mock.FirstUserID, cfg.AdminUsername, cfg.AdminPassword)
	if err != nil {
		return fmt.Errorf("create the first admin: %w", err)
	}
	if generated != "" {
		log.Warn("created the first admin with a generated password; change it after signing in", "username", cfg.AdminUsername, "password", generated)
	}

	routes, err := router.New(handler.New(services, cfg, log), cfg, log)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           routes,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       time.Minute,
	}

	failed := make(chan error, 1)
	go func() {
		log.Info("Cinémathèque API listening", "addr", cfg.Addr, "origins", cfg.AllowedOrigins)
		failed <- srv.ListenAndServe()
	}()

	select {
	case err := <-failed:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}

// open chooses the implementations behind the services: PostgreSQL and MinIO when
// they are configured, mock data and simulated files otherwise.
func open(ctx context.Context, cfg config.Config, log *slog.Logger) (service.Deps, func(), error) {
	deps := service.Deps{Metadata: mock.NewMetadata(), Now: time.Now}
	if (cfg.Database.Host == "") != (cfg.ObjectStore.Endpoint == "") {
		return deps, nil, errors.New("set both CINEMATHEQUE_DB_HOST and CINEMATHEQUE_S3_ENDPOINT, or neither for mock data")
	}

	if cfg.Database.Host == "" {
		users, err := file.OpenUsers(filepath.Join(cfg.DataDir, "users.json"))
		if err != nil {
			return deps, nil, err
		}
		s := mock.NewStore(time.Now)
		deps.Movies, deps.Media, deps.Subtitles, deps.Users, deps.Watchlist, deps.Progress, deps.Activity = s.Movies(), s.Media(), s.Subtitles(), users, s.Watchlist(), s.Progress(), s.Activity()
		deps.Streams, deps.StorageCapacity = service.DemoReel{}, cfg.StorageCapacity
		log.Info("using mock data")
		return deps, func() {}, nil
	}

	files, err := storage.Open(ctx, cfg.ObjectStore)
	if err != nil {
		return deps, nil, fmt.Errorf("open MinIO at %s: %w", cfg.ObjectStore.Endpoint, err)
	}
	s, err := postgres.Open(ctx, postgres.URL(cfg.Database))
	if err != nil {
		return deps, nil, fmt.Errorf("open PostgreSQL at %s: %w", cfg.Database.Host, err)
	}
	deps.Movies, deps.Media, deps.Subtitles, deps.Users, deps.Watchlist, deps.Progress, deps.Activity = s.Movies(), s.Media(), s.Subtitles(), s.Users(), s.Watchlist(), s.Progress(), s.Activity()
	deps.Files, deps.Metadata = files, wikipedia.New()
	deps.OnlineSubtitles = opensubtitles.New()
	if cfg.SampleData {
		n, err := mock.CopySamples(ctx, s.Movies())
		if err != nil {
			s.Close()
			return deps, nil, fmt.Errorf("add sample films: %w", err)
		}
		log.Info("sample films added", "count", n)
	}
	log.Info("using PostgreSQL and MinIO", "database", cfg.Database.Host, "storage", cfg.ObjectStore.Endpoint, "bucket", cfg.ObjectStore.Bucket)
	stop := s.Close
	if cfg.ConvertLimit > 0 && len(os.Args) == 1 { // not for one-off commands
		converter, err := transcode.New(cfg.ConvertDir, cfg.ConvertLimit, log)
		if err != nil {
			log.Warn("films play in their original quality only", "reason", err)
		} else {
			deps.Converter = converter
			stop = func() { converter.Close(); s.Close() }
		}
	}
	deps.Streams = service.StoredFiles{Files: files, Converter: deps.Converter}
	return deps, stop, nil
}
