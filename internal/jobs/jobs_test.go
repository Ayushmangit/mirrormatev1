package jobs

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/Ayushmangit/mirrormatev1/internal/db"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dsn := os.Getenv("DB_ADDR")
	if dsn == "" {
		t.Fatal("DB_ADDR must be set")
	}

	database, err := db.New(dsn, "5m", 5, 10)
	if err != nil {
		t.Fatal(err)
	}

	_, err = database.ExecContext(context.Background(), `TRUNCATE TABLE jobs RESTART IDENTITY`)
	if err != nil {
		database.Close()
		t.Fatal(err)
	}

	t.Cleanup(func() {
		database.Close()
	})

	return database
}

// Eight workers empty a queue of 200 jobs at the same time.
// Every job must run exactly once.
func TestEveryJobRunsOnce(t *testing.T) {
	db := newTestDB(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	const n = 200

	for i := range n {
		if err := Enqueue(ctx, db, "count", i); err != nil {
			t.Fatal(err)
		}
	}

	var mu sync.Mutex
	ran, left := make([]int, n), n

	w := NewWorker(db)
	w.Handle("count", func(ctx context.Context, payload []byte) error {
		var i int
		if err := json.Unmarshal(payload, &i); err != nil {
			return err
		}

		mu.Lock()
		defer mu.Unlock()

		ran[i]++
		if left--; left == 0 {
			cancel()
		}

		return nil
	})

	w.Run(ctx, 8, time.Millisecond, time.Minute, time.Minute)

	for i, times := range ran {
		if times != 1 {
			t.Errorf("job %d ran %d times, want 1", i, times)
		}
	}
}

// A job enqueued in a transaction that rolls back was never there.
func TestEnqueueRollsBack(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()

	w := NewWorker(db)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()

	if err := Enqueue(ctx, tx, "count", 1); err != nil {
		t.Fatal(err)
	}

	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}

	if ok, err := w.RunOne(ctx); ok || err != nil {
		t.Fatalf("after a rollback: ran = %v, err = %v, want no job", ok, err)
	}
}
