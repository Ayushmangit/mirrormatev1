package jobs

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

type DB interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func Enqueue(ctx context.Context, db DB, kind string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	_, err = db.ExecContext(
		ctx,
		`insert into jobs (kind, payload, created_at, run_at) values ($1, $2, $3, $3)`,
		kind,
		data,
		time.Now(),
	)

	return err
}
