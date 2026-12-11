package main

import (
	"encoding/json"
	"errors"
	"net/http"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
)

type CreateCareerPreferencePayload struct {
	LookingFor         []string `json:"looking_for" validate:"required,min=1,dive,oneof=internships jobs"`
	AvailabilityToWork string   `json:"availability_to_work" validate:"required,oneof=1_month 2_months 3_months more_than_3_months"`
	PreferredLocation  []string `json:"preferred_location" validate:"required,dive,required,min=1"`
}

func (app *application) saveCareerPreferenceHandler(w http.ResponseWriter, r *http.Request) {
	user := getUserFromCtx(r)
	if user == nil {
		app.UnAuthorized(w, r, domain.ErrUnauthorized)
		return
	}

	var payload CreateCareerPreferencePayload

	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		app.BadRequest(w, r, err)
		return
	}

	err = Validate.Struct(payload)
	if err != nil {
		app.BadRequest(w, r, err)
		return
	}

	preference := &domain.CareerPreference{
		UserID:             user.ID,
		LookingFor:         payload.LookingFor,
		AvailabilityToWork: payload.AvailabilityToWork,
		PreferredLocation:  payload.PreferredLocation,
	}

	err = app.service.CareerPreference.Save(r.Context(), preference)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			app.NotFound(w, r, err)
		default:
			app.InternalServerError(w, r, err)
		}
		return
	}

	err = app.jsonResponse(w, http.StatusOK, map[string]any{"career_preference": preference})
	if err != nil {
		app.InternalServerError(w, r, err)
	}
}

func (app *application) getCareerPreferenceHandler(w http.ResponseWriter, r *http.Request) {
	user := getUserFromCtx(r)
	if user == nil {
		app.UnAuthorized(w, r, domain.ErrUnauthorized)
		return
	}

	preference, err := app.service.CareerPreference.GetByUserID(r.Context(), user.ID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			app.NotFound(w, r, err)
			return
		}

		app.InternalServerError(w, r, err)
		return
	}

	err = app.jsonResponse(w, http.StatusOK, map[string]any{"career_preference": preference})
	if err != nil {
		app.InternalServerError(w, r, err)
	}
}
