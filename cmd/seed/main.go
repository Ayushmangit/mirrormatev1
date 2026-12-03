// Command seed fills the database with a made-up social graph, for load tests.
// The same flags always build the same graph.
package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"time"

	"github.com/Ayushmangit/mirrormatev1/internal/db"
	"github.com/Ayushmangit/mirrormatev1/internal/env"
	"github.com/lib/pq"
)

func main() {
	users := flag.Int("users", 100_000, "how many users to create")
	seed := flag.Uint64("seed", 1, "the same seed always builds the same graph")
	flag.Parse()

	if err := run(context.Background(), *users, *seed); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

// load copies rows into one table using PostgreSQL COPY.
func load(
	ctx context.Context,
	conn *sql.Conn,
	table string,
	cols []string,
	next func() ([]any, error),
) error {
	start := time.Now()

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin copy %s: %w", table, err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, pq.CopyIn(table, cols...))
	if err != nil {
		return fmt.Errorf("prepare copy %s: %w", table, err)
	}

	var count int64

	for {
		values, err := next()
		if err != nil {
			stmt.Close()
			return fmt.Errorf("generate %s: %w", table, err)
		}

		if values == nil {
			break
		}

		if _, err := stmt.ExecContext(ctx, values...); err != nil {
			stmt.Close()
			return fmt.Errorf("copy %s: %w", table, err)
		}

		count++
	}

	// Flush the COPY operation.
	if _, err := stmt.ExecContext(ctx); err != nil {
		stmt.Close()
		return fmt.Errorf("flush copy %s: %w", table, err)
	}

	if err := stmt.Close(); err != nil {
		return fmt.Errorf("close copy %s: %w", table, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit copy %s: %w", table, err)
	}

	fmt.Printf("%-8s %9d rows  %5.1fs\n",
		table, count, time.Since(start).Seconds())

	return nil
}

func run(ctx context.Context, users int, seed uint64) error {
	if users < 1000 {
		return errors.New("--users must be at least 1000")
	}

	url := env.GetString("DB_ADDR", "postgres://admin:adminpassword@localhost:5433/mirrormate?sslmode=disable")
	if url == "" {
		return errors.New("DATABASE_URL is not set")
	}

	database, err := db.New(url, "5m", 5, 10)
	if err != nil {
		return fmt.Errorf("connect to postgres: %w", err)
	}
	defer database.Close()

	// Reserve one connection for the entire seed operation.
	conn, err := database.Conn(ctx)
	if err != nil {
		return fmt.Errorf("get database connection: %w", err)
	}
	defer conn.Close()

	// Start from nothing, so the first user is always id 1.
	if _, err := conn.ExecContext(ctx,
		`truncate users, posts, follows restart identity`); err != nil {
		return err
	}

	r := rand.New(rand.NewPCG(seed, 0))
	big := rand.NewZipf(r, 1.2, 5, uint64(users-1))

	// Pick chooses an account: one time in five a big name,
	// otherwise anybody.
	pick := func() int64 {
		if r.IntN(5) == 0 {
			return int64(big.Uint64()) + 1
		}
		return r.Int64N(int64(users)) + 1
	}

	// Users
	i := 0
	err = load(ctx, conn, "users",
		[]string{"handle", "email", "password"},
		func() ([]any, error) {
			if i >= users {
				return nil, nil
			}
			i++

			password := sha256.Sum256(
				fmt.Appendf(nil, "12345678", i),
			)

			return []any{
				fmt.Sprintf("user%d", i),
				fmt.Sprintf("user%d@example.com", i),
				password[:],
			}, nil
		},
	)
	if err != nil {
		return err
	}

	// Follows
	follower, left := int64(0), 0
	seen := map[int64]bool{}

	err = load(ctx, conn, "follows",
		[]string{"follower_id", "followee_id"},
		func() ([]any, error) {
			if left == 0 {
				if follower++; follower > int64(users) {
					return nil, nil
				}

				left = 10 + int(190*math.Pow(r.Float64(), 4))
				clear(seen)
			}

			for {
				if id := pick(); id != follower && !seen[id] {
					seen[id] = true
					left--

					return []any{follower, id}, nil
				}
			}
		},
	)
	if err != nil {
		return err
	}

	// Update every user's follower count.
	_, err = conn.ExecContext(ctx, `
		update users u
		set followers_count = c.n
		from (
			select followee_id, count(*) as n
			from follows
			group by followee_id
		) c
		where u.id = c.followee_id
	`)
	if err != nil {
		return err
	}

	// Posts
	first := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	i = 0

	err = load(ctx, conn, "posts",
		[]string{"user_id", "body", "created_at"},
		func() ([]any, error) {
			if i >= 20*users {
				return nil, nil
			}
			i++

			author := pick()
			body := fmt.Sprintf("post %d, by user%d", i, author)

			return []any{
				author,
				body,
				first.Add(time.Duration(i-1) * time.Second),
			}, nil
		},
	)
	if err != nil {
		return err
	}

	// Fresh statistics for the planner, before anyone measures.
	_, err = conn.ExecContext(ctx, `vacuum analyze`)
	return err
}
