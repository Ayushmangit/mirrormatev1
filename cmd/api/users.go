package main

import (
	"errors"
	"net/http"
	"strconv"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
)

func (app *application) registerUserHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var payload domain.RegisterPayload

	if err := ReadJson(w, r, &payload); err != nil {
		app.BadRequest(w, r, err)
		return
	}

	if err := Validate.Struct(payload); err != nil {
		app.BadRequest(w, r, err)
		return
	}

	err := app.service.User.Register(ctx, payload)
	switch {
	case err == nil:
		if err := app.jsonResponse(w, http.StatusCreated, map[string]string{
			"msg": "user created",
		}); err != nil {
			app.InternalServerError(w, r, err)
		}
		return

	case errors.Is(err, domain.ErrDuplicateEmail):
		app.Conflict(w, r, errors.New("email is already registered"))
		return

	case errors.Is(err, domain.ErrDuplicateUsername):
		app.Conflict(w, r, errors.New("handle is already taken"))
		return

	default:
		app.InternalServerError(w, r, err)
		return
	}
}

func (app *application) loginUserHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var payload domain.LoginPayload
	if err := ReadJson(w, r, &payload); err != nil {
		app.BadRequest(w, r, err)
		return
	}
	if err := Validate.Struct(payload); err != nil {
		app.BadRequest(w, r, err)
		return
	}

	access_token, err := app.service.User.Login(ctx, payload)
	if err != nil {
		switch err {
		case domain.ErrNotFound:
			// NOTE: always return unauthorized if no user exist
			app.UnAuthorized(w, r, err)
		default:
			app.InternalServerError(w, r, err)
		}
		return
	}
	if err := app.jsonResponse(w, http.StatusOK, map[string]string{
		"token": access_token,
	}); err != nil {
		app.InternalServerError(w, r, err)
		return
	}
}

func (app *application) searchUsersHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	handle := q.Get("handle")

	limit := 20
	if raw := q.Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			app.BadRequest(w, r, err)
			return
		}
		limit = parsed
	}

	users, err := app.service.User.Search(r.Context(), handle, limit)
	if err != nil {
		if errors.Is(err, domain.ErrBadRequest) {
			app.BadRequest(w, r, err)
			return
		}
		app.InternalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, map[string]any{
		"users": users,
	}); err != nil {
		app.InternalServerError(w, r, err)
		return
	}
}

func (app *application) getMeHandler(w http.ResponseWriter, r *http.Request) {
	user := getUserFromCtx(r)
	if user == nil {
		app.UnAuthorized(w, r, domain.ErrUnauthorized)
		return
	}
	if err := app.jsonResponse(w, http.StatusOK, map[string]any{
		"user": user,
	}); err != nil {
		app.InternalServerError(w, r, err)
		return
	}
}
