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
	big, err := strconv.Atoi(cmp.Or(os.Getenv("BIG_ACCOUNT"), "1000"))
	if err != nil {
		return fmt.Errorf("BIG_ACCOUNT: %w", err)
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

	w.Run(ctx, time.Second)
	logger.Info("worker stopped")
	return nil
}
