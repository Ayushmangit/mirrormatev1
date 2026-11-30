package main

import (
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

	app.logger.Info("user from request context",
		"userIsNil", user == nil,
	)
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
