package guestdocumentscans

import (
	"errors"
	"io"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	guestID, err := r.PathInt("guest")
	if err != nil {
		return web.Fail(err)
	}
	docID, err := r.PathInt("doc")
	if err != nil {
		return web.Fail(err)
	}

	prop := appmiddleware.CurrentProperty(r)
	data, mime, err := actions.ReadIdentityDocumentScan(r, prop, models.CurrentUser(r), guestID, docID, r.PathValue("side"))
	if err != nil {
		if db.IsNotFound(err) || errors.Is(err, actions.ErrIDDocScanMissing) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	return web.Stream(func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	}).WithHeader("Content-Type", mime).
		WithHeader("Cache-Control", "no-store").
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Content-Disposition", "inline")
}
