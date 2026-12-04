package guestdocumentreveals

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	guestID, err := r.PathInt("guest")
	if err != nil {
		return web.Fail(err)
	}
	docID, err := r.PathInt("doc")
	if err != nil {
		return web.Fail(err)
	}

	prop := appmiddleware.CurrentProperty(r)
	number, err := actions.RevealIdentityDocument(r, prop, models.CurrentUser(r), guestID, docID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"number": number}).WithHeader("Cache-Control", "no-store")
}
