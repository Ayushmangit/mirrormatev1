package main

import (
	"errors"
	"net/http"
	"strconv"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/go-chi/chi/v5"
)

func (app *application) listEducationHandler(w http.ResponseWriter, r *http.Request) {
	user := getUserFromCtx(r)
	if user == nil {
		app.UnAuthorized(w, r, domain.ErrUnauthorized)
		return
	}

	educations, err := app.service.Education.List(r.Context(), user.ID)
	if err != nil {
		if errors.Is(err, domain.ErrBadRequest) {
			app.BadRequest(w, r, err)
			return
		}
		app.InternalServerError(w, r, err)
		return
	}
	if err := app.jsonResponse(w, http.StatusOK, map[string]any{"educations": educations}); err != nil {
		app.InternalServerError(w, r, err)
	}
}

func (app *application) createEducationHandler(w http.ResponseWriter, r *http.Request) {
	user := getUserFromCtx(r)
	if user == nil {
		app.UnAuthorized(w, r, domain.ErrUnauthorized)
		return
	}

	var payload domain.CreateEducationPayload
	if err := ReadJson(w, r, &payload); err != nil {
		app.BadRequest(w, r, err)
		return
	}
	if err := Validate.Struct(payload); err != nil {
		app.BadRequest(w, r, err)
		return
	}

	education, err := app.service.Education.Create(r.Context(), user.ID, payload)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrBadRequest):
			app.BadRequest(w, r, err)
		case errors.Is(err, domain.ErrConflict):
			app.Conflict(w, r, err)
		default:
			app.InternalServerError(w, r, err)
		}
		return
	}
	if err := app.jsonResponse(w, http.StatusCreated, map[string]any{"education": education}); err != nil {
		app.InternalServerError(w, r, err)
	}
}

func (app *application) updateEducationHandler(w http.ResponseWriter, r *http.Request) {
	educationID, err := strconv.ParseInt(chi.URLParam(r, "educationID"), 10, 64)
	if err != nil || educationID <= 0 {
		app.BadRequest(w, r, domain.ErrBadRequest)
		return
	}

	user := getUserFromCtx(r)
	if user == nil {
		app.UnAuthorized(w, r, domain.ErrUnauthorized)
		return
	}

	var payload domain.CreateEducationPayload

	if err := ReadJson(w, r, &payload); err != nil {
		app.BadRequest(w, r, domain.ErrBadRequest)
		return
	}

	if err := Validate.Struct(payload); err != nil {
		app.BadRequest(w, r, err)
		return
	}

	education := &domain.Education{
		ID:           educationID,
		UserID:       user.ID,
		Institution:  payload.Institution,
		Degree:       payload.Degree,
		FieldOfStudy: payload.FieldOfStudy,
		StartDate:    payload.StartDate,
		EndDate:      payload.EndDate,
	}

	if err := app.service.Education.Update(r.Context(), education); err != nil {
		switch {
		case errors.Is(err, domain.ErrBadRequest):
			app.BadRequest(w, r, err)
		case errors.Is(err, domain.ErrNotFound):
			app.NotFound(w, r, err)
		default:
			app.InternalServerError(w, r, err)
		}
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, map[string]string{
		"message": "education updated successfully",
	}); err != nil {
		app.InternalServerError(w, r, err)
	}
}
