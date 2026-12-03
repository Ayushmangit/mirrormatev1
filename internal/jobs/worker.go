package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

type Handler func(ctx context.Context, payload []byte) error

type Worker struct {
	db       *sql.DB
	handlers map[string]Handler
}

func NewWorker(db *sql.DB) *Worker {
	return &Worker{
		db:       db,
		handlers: make(map[string]Handler),
	}
}

func (w *Worker) Handle(kind string, h Handler) {
	w.handlers[kind] = h
}

type job struct {
	id      int64
	kind    string
	payload []byte
}

func (w *Worker) claim(ctx context.Context) (job, error) {
	var j job

	query := `
		UPDATE jobs
		SET status = 'running'
		WHERE id = (
			SELECT id
			FROM jobs
			WHERE status = 'waiting'
			ORDER BY id
			LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id, kind, payload
	`

	err := w.db.QueryRowContext(ctx, query).
		Scan(&j.id, &j.kind, &j.payload)

	return j, err
}

func (w *Worker) RunOne(ctx context.Context) (bool, error) {
	j, err := w.claim(ctx)

	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("claim a job: %w", err)
	}

	handler, ok := w.handlers[j.kind]
	if !ok {
		err = fmt.Errorf("no handler registered for job kind %q", j.kind)
	} else {
		err = handler(ctx, j.payload)
	}

	if err != nil {
		_, backErr := w.db.ExecContext(
			ctx,
			`UPDATE jobs SET status = 'waiting' WHERE id = $1`,
			j.id,
		)

		return true, errors.Join(
			fmt.Errorf("job %d (%s): %w", j.id, j.kind, err),
			backErr,
		)
	}

	_, err = w.db.ExecContext(
		ctx,
		`DELETE FROM jobs WHERE id = $1`,
		j.id,
	)
	if err != nil {
		return true, fmt.Errorf("delete completed job %d: %w", j.id, err)
	}

	return true, nil
}

func (w *Worker) Run(ctx context.Context, poll time.Duration) {
	for ctx.Err() == nil {
		start := time.Now()
		done := 0

		for ctx.Err() == nil {
			// Let an already claimed job finish during graceful shutdown.
			ok, err := w.RunOne(context.WithoutCancel(ctx))
			if err != nil {
				slog.Error("job failed", "error", err)
			}

			if !ok || err != nil {
				break
			}

			done++
		}

		if done > 0 {
			took := time.Since(start).Round(time.Millisecond)
			slog.Info("jobs done", "count", done, "took", took.String())
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(poll):
		}
	}
}
