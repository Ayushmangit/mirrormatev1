package cachex

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// Max is how many posts one timeline keeps.
const (
	Max = 800
	ttl = 7 * 24 * time.Hour
)

type Store struct {
	db  *sql.DB
	rdb *redis.Client
	big int
}

func New(db *sql.DB, rdb *redis.Client, big int) *Store {
	return &Store{
		db:  db,
		rdb: rdb,
		big: big,
	}
}

// key is where a reader's timeline lives in Redis.
func key(user int64) string {
	return "timeline:" + strconv.FormatInt(user, 10)
}

// add puts a post into a timeline that exists.
// A reader without a timeline gets none.
var add = redis.NewScript(`
	if redis.call('EXISTS', KEYS[1]) == 0 then
		return 0
	end

	redis.call('ZADD', KEYS[1], ARGV[1], ARGV[1])

	return redis.call('ZREMRANGEBYRANK', KEYS[1], 1, -ARGV[2] - 1)
`)

// Push adds a post to the timelines of people who follow its author.
func (s *Store) Push(ctx context.Context, author, post int64) error {
	rows, err := s.db.QueryContext(ctx, `
		SELECT follower_id
		FROM follows
		WHERE followee_id = $1
		AND (
			SELECT followers_count
			FROM users
			WHERE id = $1
		) < $2
	`, author, s.big)
	if err != nil {
		return err
	}
	defer rows.Close()

	var followers []int64

	for rows.Next() {
		var followerID int64

		if err := rows.Scan(&followerID); err != nil {
			return err
		}

		followers = append(followers, followerID)
	}

	if err := rows.Err(); err != nil {
		return err
	}

	if len(followers) == 0 {
		return nil
	}

	if err := add.Load(ctx, s.rdb).Err(); err != nil {
		return err
	}

	pipe := s.rdb.Pipeline()

	for _, id := range followers {
		add.EvalSha(
			ctx,
			pipe,
			[]string{key(id)},
			post,
			Max,
		)
	}

	_, err = pipe.Exec(ctx)
	return err
}

// FANOUT is the kind of job that pushes one post to its author's followers.
const FANOUT = "fanout"

// FanOutArgs is that job's payload.
type FanOutArgs struct {
	Author int64 `json:"author"`
	Post   int64 `json:"post"`
}

// RunFanOut handles a FanOut job.
func (s *Store) RunFanOut(ctx context.Context, payload []byte) error {
	var args FanOutArgs

	if err := json.Unmarshal(payload, &args); err != nil {
		return err
	}

	return s.Push(ctx, args.Author, args.Post)
}

// Page returns up to n post IDs below cursor from a reader's feed,
// newest first.
func (s *Store) Page(
	ctx context.Context,
	user, cursor int64,
	n int,
) ([]int64, error) {
	if n <= 0 {
		return []int64{}, nil
	}

	timelineKey := key(user)

	below := redis.ZRangeArgs{
		Key:     timelineKey,
		Start:   "(" + strconv.FormatInt(cursor, 10),
		Stop:    "-inf",
		ByScore: true,
		Rev:     true,
		Count:   int64(n),
	}

	var ids []int64

	err := s.rdb.ZRangeArgs(ctx, below).ScanSlice(&ids)
	if err != nil {
		return nil, err
	}

	// Check whether the timeline exists.
	exists, err := s.rdb.Exists(ctx, timelineKey).Result()
	if err != nil {
		return nil, err
	}

	// Build the timeline on a cache miss.
	if exists == 0 {
		if err := s.build(ctx, user); err != nil {
			return nil, err
		}

		if err := s.rdb.ZRangeArgs(ctx, below).ScanSlice(&ids); err != nil {
			return nil, err
		}
	}

	// Pull posts from large accounts directly from PostgreSQL.
	pulled, err := s.fromFollows(ctx, user, cursor, n, s.big)
	if err != nil {
		return nil, err
	}

	return merge(ids, pulled, n), nil
}

// merge joins two lists of post IDs into one,
// newest first, with at most n results.
func merge(a, b []int64, n int) []int64 {
	ids := slices.Concat(a, b)

	slices.SortFunc(ids, func(x, y int64) int {
		return cmp.Compare(y, x)
	})

	ids = slices.Compact(ids)

	return ids[:min(n, len(ids))]
}

// fromFollows fetches the newest posts from followed accounts
// with at least atLeast followers.
func (s *Store) fromFollows(
	ctx context.Context,
	user, cursor int64,
	n, atLeast int,
) ([]int64, error) {
	if n <= 0 {
		return []int64{}, nil
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT p.id
		FROM follows f
		JOIN users u
			ON u.id = f.followee_id
			AND u.followers_count >= $4
		CROSS JOIN LATERAL (
			SELECT id
			FROM posts
			WHERE user_id = f.followee_id
			AND id < $2
			ORDER BY id DESC
			LIMIT $3
		) p
		WHERE f.follower_id = $1
		ORDER BY p.id DESC
		LIMIT $3
	`, user, cursor, n, atLeast)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int64

	for rows.Next() {
		var id int64

		if err := rows.Scan(&id); err != nil {
			return nil, err
		}

		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return ids, nil
}

// build fills a reader's timeline from PostgreSQL.
func (s *Store) build(ctx context.Context, user int64) error {
	ids, err := s.fromFollows(
		ctx,
		user,
		math.MaxInt64,
		Max,
		0,
	)
	if err != nil {
		return err
	}

	zs := make([]redis.Z, 0, len(ids)+1)

	// Marker ensures Redis knows this timeline exists,
	// even when the reader follows nobody.
	zs = append(zs, redis.Z{
		Score:  0,
		Member: int64(0),
	})

	for _, id := range ids {
		zs = append(zs, redis.Z{
			Score:  float64(id),
			Member: id,
		})
	}

	pipe := s.rdb.Pipeline()

	pipe.Del(ctx, key(user))
	pipe.ZAdd(ctx, key(user), zs...)
	pipe.Expire(ctx, key(user), ttl)

	_, err = pipe.Exec(ctx)
	return err
}

// Drop forgets a reader's timeline.
// Their next read builds it again.
func (s *Store) Drop(ctx context.Context, user int64) error {
	return s.rdb.Del(ctx, key(user)).Err()
}
