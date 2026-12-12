package main

import (
	"errors"
	"net/http"
	"strconv"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
)

func (app *application) createEmploymentHandler(w http.ResponseWriter, r *http.Request) {
	user := getUserFromCtx(r)
	if user == nil {
		app.UnAuthorized(w, r, domain.ErrUnauthorized)
		return
	}

	var payload domain.CreateEmploymentPayload

	if err := ReadJson(w, r, &payload); err != nil {
		app.BadRequest(w, r, err)
		return
	}

	if err := Validate.Struct(payload); err != nil {
		app.BadRequest(w, r, err)
		return
	}

	employment, err := app.service.Employment.Create(r.Context(), user.ID, payload)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrBadRequest):
			app.BadRequest(w, r, err)
		case errors.Is(err, domain.ErrNotFound):
			http.NotFound(w, r)
		default:
			app.InternalServerError(w, r, err)
		}
		return
	}

	if err := app.jsonResponse(w, http.StatusCreated, map[string]any{
		"employment": employment,
	}); err != nil {
		app.InternalServerError(w, r, err)
	}
}

func (app *application) getEmploymentHandler(w http.ResponseWriter, r *http.Request) {
	user := getUserFromCtx(r)
	if user == nil {
		app.UnAuthorized(w, r, domain.ErrUnauthorized)
		return
	}

	employmentID, err := strconv.ParseInt(r.PathValue("employmentID"), 10, 64)
	if err != nil || employmentID <= 0 {
		app.BadRequest(w, r, domain.ErrBadRequest)
		return
	}

	employment, err := app.service.Employment.Get(r.Context(), employmentID, user.ID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		if errors.Is(err, domain.ErrBadRequest) {
			app.BadRequest(w, r, err)
			return
		}

		app.InternalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, map[string]any{
		"employment": employment,
	}); err != nil {
		app.InternalServerError(w, r, err)
	}
}

func (app *application) updateEmploymentHandler(w http.ResponseWriter, r *http.Request) {
	user := getUserFromCtx(r)
	if user == nil {
		app.UnAuthorized(w, r, domain.ErrUnauthorized)
		return
	}

	employmentID, err := strconv.ParseInt(r.PathValue("employmentID"), 10, 64)
	if err != nil || employmentID <= 0 {
		app.BadRequest(w, r, domain.ErrBadRequest)
		return
	}

	var payload domain.CreateEmploymentPayload

	if err := ReadJson(w, r, &payload); err != nil {
		app.BadRequest(w, r, err)
		return
	}

	if err := Validate.Struct(payload); err != nil {
		app.BadRequest(w, r, err)
		return
	}

	employment, err := app.service.Employment.Update(
		r.Context(),
		employmentID,
		user.ID,
		payload,
	)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrBadRequest):
			app.BadRequest(w, r, err)
		case errors.Is(err, domain.ErrNotFound):
			http.NotFound(w, r)
		default:
			app.InternalServerError(w, r, err)
		}
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, map[string]any{
		"employment": employment,
	}); err != nil {
		app.InternalServerError(w, r, err)
	}
}

func (app *application) deleteEmploymentHandler(w http.ResponseWriter, r *http.Request) {
	user := getUserFromCtx(r)
	if user == nil {
		app.UnAuthorized(w, r, domain.ErrUnauthorized)
		return
	}

	employmentID, err := strconv.ParseInt(r.PathValue("employmentID"), 10, 64)
	if err != nil || employmentID <= 0 {
		app.BadRequest(w, r, domain.ErrBadRequest)
		return
	}

	err = app.service.Employment.Delete(r.Context(), employmentID, user.ID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrBadRequest):
			app.BadRequest(w, r, err)
		case errors.Is(err, domain.ErrNotFound):
			http.NotFound(w, r)
		default:
			app.InternalServerError(w, r, err)
		}
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, map[string]string{
		"msg": "employment deleted",
	}); err != nil {
		app.InternalServerError(w, r, err)
	}
}

// Public endpoint: GET /v1/users/{handle}/employments
func (app *application) listEmploymentsHandler(w http.ResponseWriter, r *http.Request) {
	handle := r.PathValue("handle")

	user, err := app.service.User.GetByHandle(r.Context(), handle)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		if errors.Is(err, domain.ErrBadRequest) {
			app.BadRequest(w, r, err)
			return
		}

		app.InternalServerError(w, r, err)
		return
	}

	employments, err := app.service.Employment.List(r.Context(), user.ID)
	if err != nil {
		if errors.Is(err, domain.ErrBadRequest) {
			app.BadRequest(w, r, err)
			return
		}

		app.InternalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, map[string]any{
		"employments": employments,
	}); err != nil {
		app.InternalServerError(w, r, err)
	}
}
