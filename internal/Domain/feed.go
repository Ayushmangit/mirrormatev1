package domain

import "time"

// post is one post in a feed, with its author's handle.
type FeedPost struct {
	ID        int64     `json:"id"`
	Handle    string    `json:"handle"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

// Page is one page of a feed. NextCursor is null on the last page
type Page struct {
	NextCursor *int64     `json:"next_cursor"`
	Posts      []FeedPost `json:"posts"`
}
