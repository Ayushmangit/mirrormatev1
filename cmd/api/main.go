package main

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/Ayushmangit/mirrormatev1/internal/auth"
	"github.com/Ayushmangit/mirrormatev1/internal/db"
	"github.com/Ayushmangit/mirrormatev1/internal/env"
	"github.com/Ayushmangit/mirrormatev1/internal/service"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application exited with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config{
		addr: env.GetString("ADDR", ":8080"),
		db: dbConfig{
			dsn:             env.GetString("DB_ADDR", "postgres://admin:adminpassword@localhost:5433/mirrormate?sslmode=disable"),
			maxOpenConns:    env.GetInt("DB_MAX_OPEN_CONNS", 30),
			maxIdleConns:    env.GetInt("DB_MAX_IDLE_CONNS", 30),
			maxConnIdleTime: env.GetString("DB_MAX_IDLE_TIME", "15m"),
		},
		env: env.GetString("ENV", "development"),
		auth: service.AuthConfig{
			Secret: env.GetString("JWT_SECRET", ""),
			Exp:    72 * time.Hour,
			Iss:    env.GetString("JWT_ISSUER", "mirrormate"),
			Aud:    env.GetString("JWT_AUDIENCE", "mirrormate"),
		},
	}

	logger := slog.New(
		slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		}),
	)

	if cfg.auth.Secret == "" {
		return fmt.Errorf("JWT_SECRET environment variable is required")
	}

	database, err := db.New(
		cfg.db.dsn,
		cfg.db.maxConnIdleTime,
		cfg.db.maxIdleConns,
		cfg.db.maxOpenConns,
	)
	if err != nil {
		return fmt.Errorf("database connection: %w", err)
	}
	defer database.Close()

	logger.Info("database connection established")

	storage := store.NewStorage(database)

	authenticator := auth.NewJWTAuthenticator(
		cfg.auth.Secret,
		cfg.auth.Aud,
		cfg.auth.Iss,
	)

	services := service.New(
		storage,
		authenticator,
		cfg.auth,
	)

	app := application{
		config:        cfg,
		logger:        logger,
		store:         storage,
		service:       services,
		authenticator: authenticator,
	}

	if err := app.run(app.mount()); err != nil {
		return fmt.Errorf("server: %w", err)
	}

	return nil
}
