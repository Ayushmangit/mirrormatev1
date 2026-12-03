package main

import (
	"errors"
	"net/http"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
)

func (app *application) followUserHandler(w http.ResponseWriter, r *http.Request) {
	handle := r.PathValue("handle")

	user := getUserFromCtx(r)
	if user == nil {
		app.UnAuthorized(w, r, domain.ErrUnauthorized)
		return
	}
	if err := app.service.Follow.Follow(r.Context(), user.ID, handle); err != nil {
		app.handleFollowError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (app *application) unfollowUserHandler(w http.ResponseWriter, r *http.Request) {
	handle := r.PathValue("handle")

	user := getUserFromCtx(r)
	if user == nil {
		app.UnAuthorized(w, r, domain.ErrUnauthorized)
		return
	}
	if err := app.service.Follow.UnFollow(r.Context(), user.ID, handle); err != nil {
		app.handleFollowError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (app *application) handleFollowError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		app.NotFound(w, r, err)
	case errors.Is(err, domain.ErrConflictFollows):
		app.Conflict(w, r, err)
	default:
		app.InternalServerError(w, r, err)
	}
}
