package main

import (
	"math"
	"net/http"
	"strconv"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
)

func (app *application) listFeedHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	// Default page size.
	limit := 20

	if raw := q.Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			app.BadRequest(w, r, err)
			return
		}
		limit = parsed
	}

	// First page starts from the newest possible post ID.
	cursor := int64(math.MaxInt64)

	if raw := q.Get("cursor"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			app.BadRequest(w, r, err)
			return
		}
		cursor = parsed
	}

	user := getUserFromCtx(r)
	if user == nil {
		app.UnAuthorized(w, r, domain.ErrUnauthorized)
		return
	}

	page, err := app.service.Feed.List(
		r.Context(),
		limit,
		user.ID,
		cursor,
	)
	if err != nil {
		app.InternalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, map[string]any{
		"page": page,
	}); err != nil {
		app.InternalServerError(w, r, err)
		return
	}
}
