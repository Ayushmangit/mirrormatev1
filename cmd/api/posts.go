package main

import (
	"errors"
	"net/http"
	"strconv"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/go-chi/chi/v5"
)

type UpdatePostRequest struct {
	Body string `json:"body" validate:"required,max=255"`
}

func (app *application) createPostHandler(w http.ResponseWriter, r *http.Request) {
	var payload domain.CreatePostPayload
	if err := ReadJson(w, r, &payload); err != nil {
		app.BadRequest(w, r, err)
		return
	}
	if err := Validate.Struct(payload); err != nil {
		app.BadRequest(w, r, err)
		return
	}
	user := getUserFromCtx(r)

	if user == nil {
		app.UnAuthorized(w, r, domain.ErrUnauthorized)
		return
	}

	payload.UserID = user.ID

	err := app.service.Post.Create(r.Context(), payload)
	if err != nil {
		app.InternalServerError(w, r, err)
		return
	}
	if err := app.jsonResponse(w, http.StatusCreated, map[string]string{
		"msg": "post created",
	}); err != nil {
		app.InternalServerError(w, r, err)
		return
	}
}

func (app *application) listUserPostsHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	limit := 20
	if raw := q.Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			app.BadRequest(w, r, err)
			return
		}
		limit = parsed
	}

	var cursor *int64
	if raw := q.Get("cursor"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			app.BadRequest(w, r, err)
			return
		}
		cursor = &parsed
	}

	page, err := app.service.Post.List(
		r.Context(),
		r.PathValue("handle"),
		limit,
		cursor,
	)

	if errors.Is(err, domain.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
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

func (app *application) listDiscoverPostsHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	q := r.URL.Query()

	limit := 21

	if raw := q.Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			app.BadRequest(w, r, err)
			return
		}

		limit = parsed
	}

	var cursor *int64

	if raw := q.Get("cursor"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			app.BadRequest(w, r, err)
			return
		}

		cursor = &parsed
	}

	page, err := app.service.Post.ListDiscover(
		r.Context(),
		limit,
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

func (app *application) updatePostHandler(w http.ResponseWriter, r *http.Request) {
	postID, err := strconv.ParseInt(chi.URLParam(r, "postID"), 10, 64)
	if err != nil {
		app.BadRequest(w, r, err)
		return
	}
	user := getUserFromCtx(r)
	if user == nil {
		app.UnAuthorized(w, r, domain.ErrUnauthorized)
		return
	}
	var req UpdatePostRequest
	if err := ReadJson(w, r, &req); err != nil {
		app.BadRequest(w, r, err)
		return
	}
	if err := Validate.Struct(req); err != nil {
		app.BadRequest(w, r, err)
		return
	}

	post := &domain.Post{
		ID:     postID,
		UserID: user.ID,
		Body:   req.Body,
	}
	if err := app.service.Post.Update(r.Context(), post); err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			app.NotFound(w, r, err)
		default:
			app.NotFound(w, r, err)
		}
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, map[string]string{
		"message": "post updated successfully",
	}); err != nil {
		app.InternalServerError(w, r, err)
	}
}
