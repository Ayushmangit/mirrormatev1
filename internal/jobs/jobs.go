package jobs

import (
	"context"
	"database/sql"
	"encoding/json"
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
		`INSERT INTO jobs (kind, payload) VALUES ($1, $2)`,
		kind,
		data,
	)

	return err
}
