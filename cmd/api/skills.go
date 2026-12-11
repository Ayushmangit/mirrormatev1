package main

import (
	"errors"
	"net/http"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
)

func (app *application) getSkillsHandler(w http.ResponseWriter, r *http.Request) {
	user := getUserFromCtx(r)
	if user == nil {
		app.UnAuthorized(w, r, domain.ErrUnauthorized)
		return
	}

	skill, err := app.service.Skill.Get(r.Context(), user.ID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			app.NotFound(w, r, err)
			return
		}
		app.InternalServerError(w, r, err)
		return
	}
	if err := app.jsonResponse(w, http.StatusOK, map[string]any{"skill": skill}); err != nil {
		app.InternalServerError(w, r, err)
	}
}

func (app *application) updateSkillsHandler(w http.ResponseWriter, r *http.Request) {
	user := getUserFromCtx(r)
	if user == nil {
		app.UnAuthorized(w, r, domain.ErrUnauthorized)
		return
	}

	var payload domain.CreateSkillPayload
	if err := ReadJson(w, r, &payload); err != nil {
		app.BadRequest(w, r, err)
		return
	}
	if err := Validate.Struct(payload); err != nil {
		app.BadRequest(w, r, err)
		return
	}

	skill, err := app.service.Skill.Update(r.Context(), user.ID, payload)
	if err != nil {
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
	if err := app.jsonResponse(w, http.StatusOK, map[string]any{"skill": skill}); err != nil {
		app.InternalServerError(w, r, err)
	}
}
