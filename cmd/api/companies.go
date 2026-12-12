package main

import (
	"errors"
	"net/http"
	"strconv"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
)

func (app *application) createCompanyHandler(w http.ResponseWriter, r *http.Request) {
	var payload domain.CreateCompanyPayload

	if err := ReadJson(w, r, &payload); err != nil {
		app.BadRequest(w, r, err)
		return
	}

	if err := Validate.Struct(payload); err != nil {
		app.BadRequest(w, r, err)
		return
	}

	company, err := app.service.Company.Create(r.Context(), payload)
	if err != nil {
		if errors.Is(err, domain.ErrBadRequest) {
			app.BadRequest(w, r, err)
			return
		}

		app.InternalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusCreated, map[string]any{
		"company": company,
	}); err != nil {
		app.InternalServerError(w, r, err)
	}
}

func (app *application) searchCompaniesHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	query := q.Get("q")
	limit := 10

	if raw := q.Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			app.BadRequest(w, r, err)
			return
		}
		limit = parsed
	}

	companies, err := app.service.Company.Search(r.Context(), query, limit)
	if err != nil {
		if errors.Is(err, domain.ErrBadRequest) {
			app.BadRequest(w, r, err)
			return
		}

		app.InternalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusOK, map[string]any{
		"companies": companies,
	}); err != nil {
		app.InternalServerError(w, r, err)
	}
}
