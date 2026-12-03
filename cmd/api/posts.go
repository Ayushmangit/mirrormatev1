package main

import (
	"errors"
	"net/http"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
)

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
	posts, err := app.service.Post.List(r.Context(), r.PathValue("handle"))
	if errors.Is(err, domain.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		app.InternalServerError(w, r, err)
		return
	}
	if err := app.jsonResponse(w, http.StatusOK, map[string]any{"posts": posts}); err != nil {
		app.InternalServerError(w, r, err)
		return
	}
}
