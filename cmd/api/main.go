package main

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/Ayushmangit/mirrormatev1/internal/auth"
	"github.com/Ayushmangit/mirrormatev1/internal/db"
	"github.com/Ayushmangit/mirrormatev1/internal/env"
	"github.com/Ayushmangit/mirrormatev1/internal/service"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
	"github.com/Ayushmangit/mirrormatev1/internal/store/cachex"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application exited with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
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
			Secret: env.GetString("JWT_SECRET", "asdfghjklqwertyuiopzxcvbnm"),
			Exp:    72 * time.Hour,
			Iss:    env.GetString("JWT_ISSUER", "mirrormate"),
			Aud:    env.GetString("JWT_AUDIENCE", "mirrormate"),
		},
		redis: redisConfig{
			addr:    env.GetString("REDIS_ADDR", "redis://localhost:6380/0"),
			db:      env.GetInt("REDIS_DB", 0),
			pw:      env.GetString("REDIS_PASSWORD", ""),
			enabled: env.GetBool("REDIS_ENABLED", true),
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
	rdb, err := cachex.Connect(ctx, cfg.redis.addr)
	if err != nil {
		return fmt.Errorf("redis client: %w", err)
	}

	big, err := strconv.Atoi(cmp.Or(os.Getenv("BIG_ACCOUNT"), "1000"))
	if err != nil {
		return fmt.Errorf("BIG_ACCOUNT: %w", err)
	}
	cacheStorage := cachex.NewStorage(database, rdb, big)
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
		cacheStorage,
	)

	app := application{
		config:        cfg,
		logger:        logger,
		store:         storage,
		service:       services,
		authenticator: authenticator,
		cache:         cacheStorage,
	}

	if err := app.run(ctx, app.mount()); err != nil {
		return fmt.Errorf("server: %w", err)
	}

	return nil
}
