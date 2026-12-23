package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Ayushmangit/mirrormatev1/internal/db"
	"github.com/Ayushmangit/mirrormatev1/internal/env"
	"github.com/Ayushmangit/mirrormatev1/internal/jobs"
	"github.com/Ayushmangit/mirrormatev1/internal/store/cachex"
)

func main() {
	if err := run(); err != nil {
		slog.Error("worker exited with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	dsn := env.GetString(
		"DB_ADDR",
		"postgres://admin:adminpassword@localhost:5433/mirrormate?sslmode=disable",
	)

	redisURL := env.GetString("REDIS_ADDR", "")
	big := env.GetInt("BIG_ACCOUNT", 1000)
	workers := env.GetInt("WORKERS", 4)
	if workers < 1 {
		return fmt.Errorf("WORKERS: %q is not a number of workers", os.Getenv("WORKERS"))
	}

	database, err := db.New(
		dsn,
		env.GetString("DB_MAX_IDLE_TIME", "15m"),
		env.GetInt("DB_MAX_IDLE_CONNS", 30),
		env.GetInt("DB_MAX_OPEN_CONNS", 30),
	)
	if err != nil {
		return fmt.Errorf("database connection: %w", err)
	}
	defer database.Close()

	rdb, err := cachex.Connect(ctx, redisURL)
	if err != nil {
		return fmt.Errorf("redis connection: %w", err)
	}
	defer rdb.Close()

	timeline := cachex.New(database, rdb, big)

	w := jobs.NewWorker(database)
	w.Handle(cachex.FANOUT, timeline.RunFanOut)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	logger.Info("worker started")

	jobTimeout, err := time.ParseDuration(env.GetString("JOB_TIMEOUT", "1m"))
	if err != nil {
		return fmt.Errorf("JOB_TIMEOUT: %w", err)
	}
	grace, err := time.ParseDuration(env.GetString("JOB_GRACE", "20s"))
	if err != nil {
		return fmt.Errorf("JOB_GRACE: %w", err)
	}

	slog.Info("working", "workers", workers, "connections", database.Stats().MaxOpenConnections)
	w.Run(ctx, workers, time.Second, jobTimeout, grace)
	logger.Info("worker stopped")
	return nil
}
