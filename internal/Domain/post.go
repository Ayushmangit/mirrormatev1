package domain

import "time"

type Post struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

type PostPage struct {
	Posts      []*FeedPost `json:"posts"`
	NextCursor *int64      `json:"next_cursor"`
}

type CreatePostPayload struct {
	Body   string `json:"body" validate:"required,max=255"`
	UserID int64  `json:"user_id"`
}
